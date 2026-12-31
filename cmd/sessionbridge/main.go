// Command sessionbridge backs up, restores, and syncs Claude Desktop / Claude Code / Antigravity local state.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"sessionbridge/internal/app"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/config"
	"sessionbridge/internal/gui"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/restore"
	"sessionbridge/internal/tui"
	"sessionbridge/internal/update"
)

const usage = `sessionbridge ` + backup.ToolVersion + ` — back up, restore, and sync local AI-app state

usage:
  sessionbridge [--gui | --tui] [--no-open] [--listen ADDR]  open Desktop UI (default) or Terminal UI (toggle anytime)
  sessionbridge discover [--json]                   show what would be backed up and whether apps run
  sessionbridge sessions [--profile a,b] [--json]   list individual sessions and their keys
  sessionbridge delete-session KEY [--yes]          permanently delete one local session (dry run without --yes)
  sessionbridge backup   [--profile a,b | --session k1,k2] [--optional] [--dest DIR] [--verify] [--upload]
  sessionbridge list     [--dest DIR]
  sessionbridge verify   ARCHIVE
  sessionbridge restore  ARCHIVE [--profile a,b | --session k1,k2 [--to FOLDER]] [--on-conflict POLICY] [--allow-plain] [--yes]
  sessionbridge rollback [JOURNAL] [--yes]          undo a restore using its journal (dry run without --yes)
  sessionbridge clean    [--older-than 7d] [--yes]  remove old quarantine folders and pre-restore archives
  sessionbridge history  [--limit 30]               show past backup/restore/verify/rollback operations
  sessionbridge doctor                              check OS, app folders, running processes, and your server
  sessionbridge run      PRESET                     run a named backup preset from config.json
  sessionbridge sync     [--yes] [--confirm] [--push-only] [--pull-only] [--json]  pull newer & push local sessions with your server
  sessionbridge resolve  KEY local|server           pick a copy of a chat that changed on two computers
  sessionbridge pathmap  sync                       merge Windows <-> Linux pathmap entries with your server
  sessionbridge autosync status | install [--every 30m] | uninstall   manage automatic background uploads
  sessionbridge drive    connect | status | folders | mkdir NAME | use FOLDER | passphrase [--generate] | disconnect [--everywhere]
                                                    keep backups in your own Google Drive instead of a server
  sessionbridge remote   test | ls | push ARCHIVE | pull REMOTE_NAME [--allow-plain]
  sessionbridge update [--check]                    pull GitHub main (git clone) or download the latest release, install, and re-point launcher + auto-sync
  sessionbridge version                             show this build's version and commit
  sessionbridge install-desktop                     create an Omarchy .desktop launcher or Windows Start Menu shortcut

conflict policies: smart (default), keep-newer, keep-richer, skip-existing, prefer-archive
profiles:          claude-desktop, claude-code, antigravity, antigravity-ide, antigravity-cli
config:            %s
`

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return pos, nil
		}
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fe := app.FriendlyError(err)
		fmt.Fprintln(os.Stderr, "error:", fe.Summary)
		if fe.Hint != "" {
			fmt.Fprintln(os.Stderr, "hint:", fe.Hint)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 && (args[0] == "--version" || args[0] == "version") {
		fmt.Println("sessionbridge", update.Current().Short())
		return nil
	}
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		fmt.Printf(usage, config.DefaultPath())
		return nil
	}

	if len(args) == 0 || args[0] == "ui" || args[0] == "gui" || args[0] == "tui" || args[0] == "--gui" || args[0] == "--tui" || args[0] == "--no-open" || args[0] == "--listen" {
		uiFS := flag.NewFlagSet("ui", flag.ContinueOnError)
		noOpen := uiFS.Bool("no-open", false, "do not auto-launch browser window")
		listenAddr := uiFS.String("listen", "", "GUI HTTP listen address (default 127.0.0.1:0)")
		cfgPath := uiFS.String("config", config.DefaultPath(), "config file")
		wantGUI := uiFS.Bool("gui", false, "launch Desktop GUI")
		wantTUI := uiFS.Bool("tui", false, "launch Terminal UI")
		var flagArgs []string
		modeOverride := ""
		if len(args) > 0 {
			switch args[0] {
			case "gui", "--gui":
				modeOverride = config.UIModeGUI
				flagArgs = args[1:]
			case "tui", "--tui":
				modeOverride = config.UIModeTUI
				flagArgs = args[1:]
			case "ui":
				flagArgs = args[1:]
			default:
				flagArgs = args
			}
		}
		if _, err := parse(uiFS, flagArgs); err != nil {
			return err
		}
		if *wantGUI {
			modeOverride = config.UIModeGUI
		} else if *wantTUI {
			modeOverride = config.UIModeTUI
		}
		svc, err := app.New(*cfgPath)
		if err != nil {
			return err
		}
		mode := svc.Config().EffectiveUIMode()
		if modeOverride != "" {
			mode = modeOverride
		}
		return runUILoop(svc, mode, gui.Options{ListenAddr: *listenAddr, NoOpen: *noOpen})
	}

	cmd, args := args[0], args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	cfgPath := fs.String("config", config.DefaultPath(), "config file")
	dest := fs.String("dest", "", "backup directory (default from config, else ~/sessionbridge-backups)")
	profiles := fs.String("profile", "", "comma-separated profiles (default: all found)")
	optional := fs.Bool("optional", false, "include optional data (LevelDB caches, browser recordings, MCP caches)")
	yes := fs.Bool("yes", false, "apply mutating action (restore, rollback, clean)")
	asJSON := fs.Bool("json", false, "JSON output (discover, sessions)")
	sessions := fs.String("session", "", "comma-separated session keys (see `sessionbridge sessions`)")
	to := fs.String("to", "", "restore: project folder on this machine for every --session")
	policy := fs.String("on-conflict", "", "conflict policy: smart, keep-newer, keep-richer, skip-existing, prefer-archive")
	upload := fs.Bool("upload", false, "backup: upload archive to your server after completion")
	verify := fs.Bool("verify", false, "backup: verify SHA-256 checksums immediately after packing")
	olderThan := fs.Duration("older-than", 7*24*time.Hour, "clean: remove leftovers older than duration")
	limit := fs.Int("limit", 30, "history: max entries to show")
	pushOnly := fs.Bool("push-only", false, "sync: only upload local newer/missing sessions")
	pullOnly := fs.Bool("pull-only", false, "sync: only pull remote newer/missing sessions")
	allowPlain := fs.Bool("allow-plain", false, "restore, remote pull: accept an unencrypted server backup while encryption is on")
	check := fs.Bool("check", false, "update: only report whether a newer build exists")
	confirm := fs.Bool("confirm", false, "sync: ask with a desktop popup before changing anything (no answer = skip)")
	everywhere := fs.Bool("everywhere", false, "drive disconnect: also sign out your other computers")
	generate := fs.Bool("generate", false, "drive passphrase: make a strong one and show it")
	every := fs.Duration("every", 30*time.Minute, "autosync install: interval between background uploads")

	pos, err := parse(fs, args)
	if err != nil {
		return err
	}

	svc, err := app.New(*cfgPath)
	if err != nil {
		return err
	}
	cfg := svc.Config()
	if *dest != "" {
		cfg.Dest = *dest
	}
	cfg.Optional = cfg.Optional || *optional

	switch cmd {
	case "discover":
		return discover(svc, cfg, *asJSON)
	case "backup":
		var verifyPtr *bool
		if *verify {
			v := true
			verifyPtr = &v
		}
		sum, err := svc.RunBackup(context.Background(), app.BackupRequest{
			Profiles: splitList(*profiles),
			Sessions: splitList(*sessions),
			Dest:     cfg.Dest,
			Optional: cfg.Optional,
			Verify:   verifyPtr,
			Upload:   *upload,
		}, cliProgress())
		if err != nil {
			return err
		}
		fmt.Printf("\nwrote %s (%d files, %.1f MB", sum.ArchivePath, sum.FilesCount, float64(sum.SizeBytes)/1e6)
		if sum.Verified {
			fmt.Print(", verified")
		}
		if sum.RemoteUploaded != "" {
			fmt.Printf(", uploaded to %s", sum.RemoteUploaded)
		}
		fmt.Println(")")
		for _, k := range sum.Unreadable {
			fmt.Printf("  WARN: %s could not be read and is not in this backup\n", k)
		}
		return nil
	case "list":
		return list(svc, cfg)
	case "sessions":
		procs, _ := proc.List()
		ss, err := catalog.Scan(catalog.Options{Profiles: splitList(*profiles), Overrides: cfg.Overrides, Procs: procs})
		if err != nil {
			return err
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(ss)
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
		fmt.Fprintln(tw, "KEY\tUPDATED\tKB\tPROJECT\tTITLE")
		for _, s := range ss {
			fmt.Fprintf(tw, "%s\t%s\t%d\t%s\t%s\n", s.Key, s.Updated.Local().Format("2006-01-02 15:04"), s.Size/1024, s.Project, s.Title)
		}
		return tw.Flush()
	case "verify":
		if len(pos) != 1 {
			return errors.New("usage: sessionbridge verify ARCHIVE")
		}
		m, err := svc.VerifyArchive(pos[0], cliProgress())
		if err != nil {
			return err
		}
		fmt.Printf("OK: %d files, checksums match (%s, %s/%s, %s)\n", len(m.Files), m.Host, m.OS, m.Arch, m.CreatedUTC.Format("2006-01-02 15:04Z"))
		return nil
	case "restore":
		if len(pos) != 1 {
			return errors.New("usage: sessionbridge restore ARCHIVE [--profile a,b] [--yes]")
		}
		archPath := pos[0]
		if strings.HasPrefix(archPath, "remote:") {
			name := strings.TrimPrefix(archPath, "remote:")
			archPath, err = svc.RemoteDownload(context.Background(), name, *allowPlain, cliProgress())
			if err != nil {
				return err
			}
			fmt.Printf("downloaded and verified %s\n", archPath)
		}
		targets := map[string]string{}
		if *to != "" {
			for _, k := range splitList(*sessions) {
				targets[k] = *to
			}
		}
		pol := *policy
		if pol == "" {
			pol = cfg.EffectiveConflict()
		}
		if *yes {
			sum, err := svc.ApplyRestore(app.RestoreRequest{
				Archive:  archPath,
				Profiles: splitList(*profiles),
				Sessions: splitList(*sessions),
				Targets:  targets,
				Policy:   pol,
			}, cliProgress())
			if err != nil {
				return err
			}
			fmt.Print(sum.Log)
			return nil
		}
		sum, err := svc.PlanRestore(app.RestoreRequest{
			Archive:  archPath,
			Profiles: splitList(*profiles),
			Sessions: splitList(*sessions),
			Targets:  targets,
			Policy:   pol,
		}, cliProgress())
		if err != nil {
			return err
		}
		fmt.Print(sum.Log)
		return nil
	case "rollback":
		jPath := ""
		if len(pos) > 0 {
			jPath = pos[0]
		}
		res, err := svc.Rollback(jPath, *yes, cliProgress())
		if err != nil {
			return err
		}
		if !*yes {
			fmt.Printf("dry run rollback for %s: %d moves to undo, %d added files, %d DB snapshots (re-run with --yes)\n",
				res.Journal, res.MovesUndone, res.AddedMoved, res.DBsRestored)
			return nil
		}
		fmt.Printf("rolled back %s (%d moves undone, %d DB snapshots restored)\n", res.Journal, res.MovesUndone, res.DBsRestored)
		return nil
	case "clean":
		res, err := svc.CleanLeftovers(*olderThan, *yes)
		if err != nil {
			return err
		}
		if len(res.Items) == 0 {
			fmt.Println("nothing to clean")
			return nil
		}
		for _, it := range res.Items {
			fmt.Printf("  %8.1f MB  %-19s  %s\n", float64(it.Size)/1e6, it.Kind, it.Path)
		}
		if !*yes {
			fmt.Printf("\ndry run: %d item(s) totaling %.1f MB. Re-run with --yes to delete.\n", len(res.Items), float64(res.TotalBytes)/1e6)
			return nil
		}
		fmt.Printf("removed %d item(s), freed %.1f MB\n", res.Removed, float64(res.TotalBytes)/1e6)
		return nil
	case "delete-session":
		if len(pos) != 1 {
			return errors.New("usage: sessionbridge delete-session KEY [--yes]")
		}
		ss, err := svc.ScanSessions(nil)
		if err != nil {
			return err
		}
		var found *catalog.Session
		for i := range ss {
			if ss[i].Key == pos[0] {
				found = &ss[i]
				break
			}
		}
		if found == nil {
			return fmt.Errorf("session %q not found", pos[0])
		}
		if !*yes {
			fmt.Printf("DRY RUN — session would be PERMANENTLY deleted (re-run with --yes to apply):\n")
			fmt.Printf("  Title:    %s\n  Tool:     %s\n  Path:     %s\n  Messages: %d\n",
				found.Title, found.Profile, found.PrimaryPath, found.MessageCount)
			return nil
		}
		res, err := svc.DeleteSession(app.DeleteSessionRequest{
			Key:         pos[0],
			ConfirmStep: 2,
			ConfirmText: "DELETE",
		})
		if err != nil {
			return err
		}
		fmt.Printf("deleted %q (%s): %d files removed, %d DB rows removed\n",
			res.Title, res.Profile, res.FilesRemoved, res.DBRowsRemoved)
		return nil
	case "history":
		ents, err := svc.History(*limit)
		if err != nil {
			return err
		}
		if len(ents) == 0 {
			fmt.Println("no operation history yet")
			return nil
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
		fmt.Fprintln(tw, "TIME\tKIND\tSTATUS\tTARGET\tDETAIL")
		for _, e := range ents {
			target := filepath.Base(e.Archive)
			if target == "." || target == "" {
				target = e.Remote
			}
			if target == "" {
				target = filepath.Base(e.Journal)
			}
			det := e.Error
			if det == "" && e.SizeBytes > 0 {
				det = fmt.Sprintf("%.1f MB", float64(e.SizeBytes)/1e6)
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", e.Timestamp.Local().Format("2006-01-02 15:04"), e.Kind, e.Status, target, det)
		}
		return tw.Flush()
	case "doctor":
		return doctor(svc)
	case "run":
		if len(pos) != 1 {
			return errors.New("usage: sessionbridge run PRESET")
		}
		sum, err := svc.RunPreset(context.Background(), pos[0], cliProgress())
		if err != nil {
			return err
		}
		fmt.Printf("preset %q complete: %s (%.1f MB)\n", pos[0], sum.ArchivePath, float64(sum.SizeBytes)/1e6)
		return nil
	case "drive":
		return runDrive(svc, pos, *everywhere, *generate)
	case "remote":
		return runRemote(svc, pos, *allowPlain)
	case "sync":
		return runSync(svc, *yes, *pushOnly, *pullOnly, *confirm, *asJSON)
	case "resolve":
		if len(pos) != 2 {
			return errors.New("usage: sessionbridge resolve KEY local|server")
		}
		if err := svc.ResolveConflict(context.Background(), pos[0], pos[1], cliProgress()); err != nil {
			return err
		}
		fmt.Printf("kept the %s copy of %s\n", pos[1], pos[0])
		return nil
	case "pathmap":
		return runPathMap(svc, pos)
	case "autosync":
		return runAutoSync(svc, pos, *every)
	case "update":
		return runUpdate(svc, *check)
	case "install-desktop":
		p, err := gui.InstallDesktop("")
		if err != nil {
			return err
		}
		fmt.Printf("installed desktop launcher: %s\n", p)
		return nil
	}
	return fmt.Errorf("unknown command %q (try --help)", cmd)
}

func runUILoop(svc *app.Service, mode string, guiOpts gui.Options) error {
	for {
		if mode == config.UIModeGUI {
			res, err := gui.RunWithOptions(svc, guiOpts)
			if err != nil {
				return err
			}
			if !res.SwitchToTUI {
				return nil
			}
			mode = config.UIModeTUI
			continue
		}
		res, err := tui.RunWithService(svc)
		if err != nil {
			return err
		}
		if !res.SwitchToGUI {
			return nil
		}
		mode = config.UIModeGUI
	}
}

func runRemote(svc *app.Service, pos []string, allowPlain bool) error {
	if len(pos) == 0 {
		return errors.New("usage: sessionbridge remote [test | ls | push ARCHIVE | pull NAME]")
	}
	ctx := context.Background()
	switch pos[0] {
	case "test":
		res, err := svc.RemoteTest(ctx)
		if err != nil {
			return err
		}
		if svc.Config().Remote.IsDrive() {
			fmt.Printf("OK: %s folder=%s writable=%v latency=%dms\n", res.Host, res.RemoteDir, res.Writable, res.LatencyMs)
			return nil
		}
		fmt.Printf("OK: %s:%d dir=%s writable=%v fingerprint=%s latency=%dms\n",
			res.Host, res.Port, res.RemoteDir, res.Writable, res.Fingerprint, res.LatencyMs)
		return nil
	case "ls":
		list, err := svc.RemoteList(ctx)
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Println("no remote archives")
			return nil
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
		fmt.Fprintln(tw, "NAME\tMB\tENC\tMODIFIED\tFROM")
		for _, r := range list {
			from := ""
			if r.Manifest != nil {
				from = r.Manifest.Host + "/" + r.Manifest.OS
			}
			fmt.Fprintf(tw, "%s\t%.1f\t%v\t%s\t%s\n", r.Name, float64(r.Size)/1e6, r.Encrypted, r.ModTime.Local().Format("2006-01-02 15:04"), from)
		}
		return tw.Flush()
	case "push":
		if len(pos) != 2 {
			return errors.New("usage: sessionbridge remote push ARCHIVE")
		}
		rp, err := svc.RemoteUpload(ctx, pos[1], cliProgress())
		if err != nil {
			return err
		}
		fmt.Printf("uploaded to %s\n", rp)
		return nil
	case "pull":
		if len(pos) != 2 {
			return errors.New("usage: sessionbridge remote pull REMOTE_NAME")
		}
		lp, err := svc.RemoteDownload(ctx, pos[1], allowPlain, cliProgress())
		if err != nil {
			return err
		}
		fmt.Printf("downloaded and verified: %s\n", lp)
		return nil
	default:
		return fmt.Errorf("unknown remote subcommand %q", pos[0])
	}
}

func runSync(svc *app.Service, apply, pushOnly, pullOnly, confirm, asJSON bool) error {
	if pushOnly && pullOnly {
		return errors.New("cannot set both --push-only and --pull-only")
	}
	pull, push := !pushOnly, !pullOnly
	ctx, cancel := context.WithTimeout(context.Background(), svc.TransferTimeout())
	defer cancel()

	if apply && confirm {
		ok, err := confirmSync(ctx, svc, pull, push)
		if n := svc.DriveNotice(err); n != nil {
			_ = gui.Notify(n.Title, n.Body)
		}
		if err != nil || !ok {
			return err
		}
	}

	res, err := svc.RunSync(ctx, app.SyncRequest{
		Pull:   pull,
		Push:   push,
		DryRun: !apply,
	}, cliProgress())
	if err != nil {
		return err
	}
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			return err
		}
		return syncFailures(res)
	}
	if !apply {
		st := res.StatusBefore
		fmt.Printf("Sync dry run (%s -> %s):\n", st.RemoteHost, st.RemoteDir)
		fmt.Printf("  Remote newer / missing locally: %d\n", len(st.RemoteNewer))
		for _, d := range st.RemoteNewer {
			tag := d.TargetPath
			if d.Unencrypted {
				tag = "SKIPPED: UNENCRYPTED BACKUP"
			} else if d.Conflict {
				tag = "CHANGED ON BOTH: resolve"
			} else if d.NeedsMap {
				tag = "NEEDS PATHMAP"
			} else if tag == "" {
				tag = "same path"
			}
			fmt.Printf("    pull  %-22s %-32s (%s -> %s)\n", d.Key, d.Title, d.Reason, tag)
		}
		fmt.Printf("  Local newer / missing remotely: %d\n", len(st.LocalNewer))
		for _, d := range st.LocalNewer {
			fmt.Printf("    push  %-22s %-32s (%s)\n", d.Key, d.Title, d.Reason)
		}
		if len(st.RunningApps) > 0 {
			fmt.Printf("\n  Note: these apps are running, so their sessions will be skipped on pull (close them to include): %s\n", strings.Join(st.RunningApps, ", "))
		}
		if st.InSync {
			fmt.Printf("\nAlready in sync with %s.\n", place(svc))
		} else {
			fmt.Println("\nRe-run with `sessionbridge sync --yes` to apply.")
		}
		return nil
	}
	fmt.Printf("sync complete in %.1fs: pulled %d sessions (+%d added, %d updated)",
		float64(res.ElapsedMs)/1000, res.PulledSessions, res.PulledAdded, res.PulledUpdated)
	if res.Pushed {
		fmt.Printf(", pushed %d sessions to %s", res.PushedSessions, res.PushedArchive)
	}
	fmt.Println()
	for _, w := range res.Warnings {
		fmt.Println("  WARN:", w)
	}
	return syncFailures(res)
}

// syncFailures makes the command fail when some chats did not make it, so auto-sync's log shows it.
func syncFailures(res *app.SyncResult) error {
	if res.FailedSessions > 0 {
		return fmt.Errorf("%d chat(s) could not be synced (see the warnings)", res.FailedSessions)
	}
	return nil
}

// place names where backups go, inside a sentence.
func place(svc *app.Service) string {
	if svc.Config().Remote.IsDrive() {
		return "Google Drive"
	}
	return "your server"
}

// confirmSync asks the user in a desktop popup; it returns false (and changes nothing) unless they press Sync.
func confirmSync(ctx context.Context, svc *app.Service, pull, push bool) (bool, error) {
	dry, err := svc.RunSync(ctx, app.SyncRequest{Pull: pull, Push: push, DryRun: true}, nil)
	if err != nil {
		return false, err
	}
	st := dry.StatusBefore
	nPull, nPush := 0, 0
	if pull {
		for _, d := range st.RemoteNewer {
			if !d.NeedsMap && !d.Unencrypted && !slices.Contains(st.RunningApps, d.Profile) {
				nPull++
			}
		}
	}
	if push {
		nPush = len(st.LocalNewer)
	}
	if nPull+nPush == 0 {
		fmt.Printf("Already in sync with %s; nothing to confirm.\n", place(svc))
		return false, nil
	}
	var parts []string
	if nPull > 0 {
		parts = append(parts, fmt.Sprintf("download %d newer session(s) from %s", nPull, place(svc)))
	}
	if nPush > 0 {
		parts = append(parts, fmt.Sprintf("upload %d changed session(s) to %s", nPush, place(svc)))
	}
	body := "SessionBridge wants to " + strings.Join(parts, " and ") + ". Skip or ignore to cancel."
	ok, err := gui.Confirm("Sync chat sessions?", body)
	if err != nil {
		return false, fmt.Errorf("could not ask for confirmation, nothing was synced: %w", err)
	}
	if !ok {
		fmt.Println("Sync skipped: not confirmed in the popup. Nothing was changed.")
	}
	return ok, nil
}

func runUpdate(svc *app.Service, checkOnly bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	st, err := update.Check(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("running %s (%s install", st.Current.Short(), st.Mode)
	if st.Dir != "" {
		fmt.Printf(" from %s", st.Dir)
	}
	fmt.Println(")")
	if !st.Available {
		fmt.Println("You already have the latest build from main.")
		return nil
	}
	fmt.Printf("A newer build is on main (%.7s).\n", st.Latest)
	if st.Blocked != "" {
		return errors.New(st.Blocked)
	}
	if checkOnly {
		return nil
	}
	exe, err := update.Apply(ctx, cliProgress())
	if err != nil {
		return err
	}
	if err := gui.Repoint(svc, exe); err != nil {
		return err
	}
	fmt.Printf("Installed %s; the app launcher and auto-sync now use it.\n", exe)
	return nil
}

func runPathMap(svc *app.Service, pos []string) error {
	if len(pos) != 1 || pos[0] != "sync" {
		return errors.New("usage: sessionbridge pathmap sync")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := svc.SyncPathMap(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("shared PathMap synchronized: %d pairs total (+%d added locally, +%d uploaded to the server)\n",
		len(res.Pairs), res.AddedLocal, res.AddedRemote)
	return nil
}

func runAutoSync(svc *app.Service, pos []string, every time.Duration) error {
	sub := "status"
	if len(pos) > 0 {
		sub = pos[0]
	}
	switch sub {
	case "status":
		st := svc.AutoSyncStatus()
		fmt.Printf("Auto-Sync (%s): supported=%v installed=%v active=%v interval=%dm",
			st.Platform, st.Supported, st.Installed, st.Active, st.IntervalMinutes)
		if st.Detail != "" {
			fmt.Printf(" (%s)", st.Detail)
		}
		fmt.Println()
		if st.UnitPath != "" {
			fmt.Printf("  Unit: %s\n", st.UnitPath)
		}
		return nil
	case "install":
		mins := int(every / time.Minute)
		st, err := svc.InstallAutoSync(mins, "")
		if err != nil {
			return err
		}
		fmt.Printf("installed background auto-push every %d minutes (%s)\n", st.IntervalMinutes, st.UnitPath)
		return nil
	case "uninstall":
		if err := svc.UninstallAutoSync(); err != nil {
			return err
		}
		fmt.Println("removed background auto-push scheduler")
		return nil
	default:
		return fmt.Errorf("unknown autosync subcommand %q (expected status|install|uninstall)", sub)
	}
}

func doctor(svc *app.Service) error {
	osi := svc.OSInfo()
	cfg := svc.Config()
	fmt.Printf("SessionBridge Doctor\n")
	fmt.Printf("  OS:          %s (%s/%s, host=%s)\n", osi.PrettyLabel, osi.OS, osi.Arch, osi.Host)
	fmt.Printf("  Config:      %s\n", svc.ConfigPath())
	fmt.Printf("  Backup Dest: %s", cfg.Dest)
	if err := backup.CheckDestWritable(cfg.Dest); err != nil {
		fmt.Printf("  [NOT WRITABLE: %v]\n", err)
	} else {
		fmt.Println("  [writable]")
	}
	fmt.Printf("  UI Mode:     %s   Conflict Policy: %s\n", cfg.EffectiveUIMode(), cfg.EffectiveConflict())

	profs, running, perr := svc.Discover()
	if perr != nil {
		fmt.Printf("  Processes:   warning (%v)\n", perr)
	} else if len(running) == 0 {
		fmt.Println("  Processes:   all target apps closed")
	} else {
		fmt.Printf("  Processes:   running (%d profile(s) active)\n", len(running))
	}
	fmt.Println("\nApp Roots:")
	for _, pi := range profs {
		for _, r := range pi.Roots {
			p := r.Path
			if p == "" {
				p = "(not found)"
			}
			fmt.Printf("  %-16s %-6s %s\n", pi.Name, r.ID, p)
		}
	}
	fmt.Printf("\nPathMap pairs: %d\n", len(cfg.PathMap))
	if cfg.Remote.Configured() {
		res, err := svc.RemoteTest(context.Background())
		if cfg.Remote.IsDrive() {
			if err != nil {
				fmt.Printf("Google Drive: ERROR (%v)\n", err)
			} else {
				fmt.Printf("Google Drive: OK (%s, folder %s, writable=%v %dms)\n", cfg.Remote.Drive.AccountEmail, res.RemoteDir, res.Writable, res.LatencyMs)
			}
		} else if err != nil {
			fmt.Printf("your server:  ERROR (%v)\n", err)
		} else {
			fmt.Printf("your server:  OK (%s:%d writable=%v %dms)\n", res.Host, res.Port, res.Writable, res.LatencyMs)
		}
	} else {
		fmt.Println("Backup storage: no server or Google Drive connected")
	}
	return nil
}

func discover(svc *app.Service, cfg config.Config, asJSON bool) error {
	profs, _, perr := svc.Discover()
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(profs)
	}
	if perr != nil {
		fmt.Printf("warning: cannot list processes: %v\n", perr)
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "PROFILE\tVERSION\tROOT\tFILES\tMB\tPATH")
	for _, pi := range profs {
		for i, ri := range pi.Roots {
			name, ver := pi.Name, pi.Version
			if i > 0 {
				name, ver = "", ""
			}
			path := ri.Path
			if path == "" {
				path = "(not found)"
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%.1f\t%s\n", name, ver, ri.ID, ri.Files, ri.MB, path)
		}
	}
	tw.Flush()
	fmt.Printf("\nbackup dest: %s   optional data: %v\n", cfg.Dest, cfg.Optional)
	for _, pi := range profs {
		if len(pi.Running) > 0 {
			fmt.Printf("RUNNING %s: %s\n", pi.Name, strings.Join(pi.Running, ", "))
		}
	}
	return nil
}

func list(svc *app.Service, cfg config.Config) error {
	if left := restore.Leftovers(cfg.Overrides); len(left) > 0 {
		defer func() {
			fmt.Println("\nFiles replaced by earlier restores (run `sessionbridge clean` to prune):")
			for _, d := range left {
				var size int64
				filepath.WalkDir(d, func(p string, e os.DirEntry, err error) error {
					if err == nil && !e.IsDir() {
						if st, err := e.Info(); err == nil {
							size += st.Size()
						}
					}
					return nil
				})
				fmt.Printf("  %8.1f MB  %s\n", float64(size)/1e6, d)
			}
		}()
	}
	archs, err := svc.ListLocalArchives(cfg.Dest)
	if err != nil {
		return err
	}
	if len(archs) == 0 {
		fmt.Printf("no archives in %s\n", cfg.Dest)
		return nil
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "ARCHIVE\tCREATED (UTC)\tFROM\tMB\tVERIFIED\tCONTENTS")
	for _, a := range archs {
		var parts []string
		for _, pe := range a.Manifest.Profiles {
			var c []string
			for k, v := range pe.Counts {
				c = append(c, fmt.Sprintf("%s=%d", k, v))
			}
			sort.Strings(c)
			parts = append(parts, pe.Name+"("+strings.Join(c, " ")+")")
		}
		fmt.Fprintf(tw, "%s\t%s\t%s/%s\t%.1f\t%v\t%s\n",
			a.Rel, a.Manifest.CreatedUTC.Format("2006-01-02 15:04"), a.Manifest.Host, a.Manifest.OS, float64(a.Size)/1e6, a.Verified, strings.Join(parts, " "))
	}
	return tw.Flush()
}

func cliProgress() progress.Func {
	lastStage := ""
	return func(ev progress.Event) {
		if ev.Stage != "" && ev.Stage != lastStage {
			lastStage = ev.Stage
			fmt.Fprintf(os.Stderr, "[%s] %s\n", ev.Stage, ev.Label)
		}
	}
}
