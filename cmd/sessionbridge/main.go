// Command sessionbridge backs up and restores Claude Desktop / Claude Code / Antigravity local state.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/restore"
	"sessionbridge/internal/tui"
	"sessionbridge/internal/version"
)

const usage = `sessionbridge ` + backup.ToolVersion + ` — back up and restore local AI-app state

usage:
  sessionbridge                                     open the terminal UI (select sessions with checkboxes)
  sessionbridge discover [--json]                   show what would be backed up and whether apps run
  sessionbridge sessions [--profile a,b] [--json]   list individual sessions and their keys
  sessionbridge backup   [--profile a,b | --session k1,k2] [--optional] [--dest DIR]
  sessionbridge list     [--dest DIR]
  sessionbridge verify   ARCHIVE
  sessionbridge restore  ARCHIVE [--profile a,b | --session k1,k2 [--to FOLDER]] [--yes]
                     whole profiles: clean restore; --session: add/update only those sessions
                     (dry run without --yes; same OS only)

profiles: claude-desktop, claude-code, antigravity, antigravity-ide, antigravity-cli
config:   %s
          keys: dest, optional, overrides{"<profile>.<root>": "path"},
                pathmap[{"windows": "G:\\Work", "linux": "/home/me/work"}] (needed to restore across OSes)
`

type config struct {
	Dest      string            `json:"dest"`
	Optional  bool              `json:"optional"`
	Overrides map[string]string `json:"overrides"`
	PathMap   pathmap.Map       `json:"pathmap"` // [{"windows": "G:\\Work", "linux": "/home/me/work"}]
}

func configPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "sessionbridge", "config.json")
}

func loadConfig(path string) (config, error) {
	home, _ := os.UserHomeDir()
	c := config{Dest: filepath.Join(home, "sessionbridge-backups"), Overrides: map[string]string{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	if c.Overrides == nil {
		c.Overrides = map[string]string{}
	}
	return c, nil
}

// parse accepts flags before or after positional arguments.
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

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "ui" {
		cfg, err := loadConfig(configPath())
		if err != nil {
			return err
		}
		return tui.Run(tui.Config{Dest: cfg.Dest, Overrides: cfg.Overrides, PathMap: cfg.PathMap})
	}
	if args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Printf(usage, configPath())
		return nil
	}
	cmd, args := args[0], args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	cfgPath := fs.String("config", configPath(), "config file")
	dest := fs.String("dest", "", "backup directory (default from config, else ~/sessionbridge-backups)")
	profiles := fs.String("profile", "", "comma-separated profiles (default: all found)")
	optional := fs.Bool("optional", false, "include optional data (LevelDB caches, browser recordings, MCP caches)")
	yes := fs.Bool("yes", false, "apply (restore)")
	asJSON := fs.Bool("json", false, "JSON output (discover, sessions)")
	sessions := fs.String("session", "", "comma-separated session keys (see `sessionbridge sessions`)")
	to := fs.String("to", "", "restore: project folder on this machine for every --session")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	cfg, err := loadConfig(*cfgPath)
	if err != nil {
		return err
	}
	if *dest != "" {
		cfg.Dest = *dest
	}
	cfg.Optional = cfg.Optional || *optional

	switch cmd {
	case "discover":
		return discover(cfg, *asJSON)
	case "backup":
		out, m, err := backup.Run(backup.Options{Profiles: splitList(*profiles), Sessions: splitList(*sessions), Dest: cfg.Dest, Optional: cfg.Optional, Overrides: cfg.Overrides, Log: os.Stdout})
		if err != nil {
			return err
		}
		st, _ := os.Stat(out)
		fmt.Printf("\nwrote %s (%d files, %.1f MB)\n", out, len(m.Files), float64(st.Size())/1e6)
		return nil
	case "list":
		return list(cfg.Dest, cfg.Overrides)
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
		m, err := archive.Verify(pos[0])
		if err != nil {
			return err
		}
		fmt.Printf("OK: %d files, checksums match (%s, %s/%s, %s)\n", len(m.Files), m.Host, m.OS, m.Arch, m.CreatedUTC.Format("2006-01-02 15:04Z"))
		return nil
	case "restore":
		if len(pos) != 1 {
			return errors.New("usage: sessionbridge restore ARCHIVE [--profile a,b] [--yes]")
		}
		targets := map[string]string{}
		if *to != "" {
			for _, k := range splitList(*sessions) {
				targets[k] = *to
			}
		}
		_, err := restore.Run(restore.Options{Archive: pos[0], Profiles: splitList(*profiles), Sessions: splitList(*sessions), Targets: targets, Yes: *yes, PathMap: cfg.PathMap,
			SafetyDest: filepath.Join(cfg.Dest, "pre-restore"), Overrides: cfg.Overrides, Log: os.Stdout})
		return err
	}
	return fmt.Errorf("unknown command %q (try --help)", cmd)
}

type rootInfo struct {
	ID    string  `json:"id"`
	Path  string  `json:"path"`
	Files int     `json:"files"`
	MB    float64 `json:"mb"`
}

type profileInfo struct {
	Name    string     `json:"name"`
	Desc    string     `json:"desc"`
	Version string     `json:"version,omitempty"`
	Running []string   `json:"running,omitempty"`
	Roots   []rootInfo `json:"roots"`
}

func discover(cfg config, asJSON bool) error {
	procs, perr := proc.List()
	versions := version.Detect(procs)
	var out []profileInfo
	for _, p := range profile.All() {
		pi := profileInfo{Name: p.Name, Desc: p.Desc, Version: versions[p.Name], Running: profile.BusyProcs(p, procs)}
		for _, r := range p.Roots {
			ri := rootInfo{ID: r.ID, Path: profile.Resolve(p, r, cfg.Overrides)}
			if ri.Path != "" {
				rels, _ := backup.Managed(r, ri.Path, cfg.Optional)
				var size int64
				for _, rel := range rels {
					if st, err := os.Stat(filepath.Join(ri.Path, filepath.FromSlash(rel))); err == nil {
						size += st.Size()
					}
				}
				ri.Files, ri.MB = len(rels), float64(size)/1e6
			}
			pi.Roots = append(pi.Roots, ri)
		}
		out = append(out, pi)
	}
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}
	if perr != nil {
		fmt.Printf("warning: cannot list processes: %v\n", perr)
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "PROFILE\tVERSION\tROOT\tFILES\tMB\tPATH")
	for _, pi := range out {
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
	for _, pi := range out {
		if len(pi.Running) > 0 {
			fmt.Printf("RUNNING %s: %s\n", pi.Name, strings.Join(pi.Running, ", "))
		}
	}
	return nil
}

func list(dest string, overrides map[string]string) error {
	if left := restore.Leftovers(overrides); len(left) > 0 {
		defer func() {
			fmt.Println("\nFiles replaced by earlier restores (delete a folder once you no longer need it):")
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
	var archives []string
	for _, pat := range []string{"*" + archive.Ext, filepath.Join("pre-restore", "*"+archive.Ext)} {
		m, _ := filepath.Glob(filepath.Join(dest, pat))
		archives = append(archives, m...)
	}
	sort.Strings(archives)
	if len(archives) == 0 {
		fmt.Printf("no archives in %s\n", dest)
		return nil
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "ARCHIVE\tCREATED (UTC)\tFROM\tMB\tCONTENTS")
	for _, a := range archives {
		var m *archive.Manifest
		if b, err := os.ReadFile(archive.SidecarPath(a)); err == nil {
			m = new(archive.Manifest)
			if json.Unmarshal(b, m) != nil {
				m = nil
			}
		}
		if m == nil {
			var err error
			if m, err = archive.ReadManifest(a); err != nil {
				fmt.Fprintf(tw, "%s\t\t\t\tunreadable: %v\n", filepath.Base(a), err)
				continue
			}
		}
		st, _ := os.Stat(a)
		var parts []string
		for _, pe := range m.Profiles {
			var c []string
			for k, v := range pe.Counts {
				c = append(c, fmt.Sprintf("%s=%d", k, v))
			}
			sort.Strings(c)
			parts = append(parts, pe.Name+"("+strings.Join(c, " ")+")")
		}
		rel, _ := filepath.Rel(dest, a)
		fmt.Fprintf(tw, "%s\t%s\t%s/%s\t%.1f\t%s\n", rel, m.CreatedUTC.Format("2006-01-02 15:04"), m.Host, m.OS, float64(st.Size())/1e6, strings.Join(parts, " "))
	}
	return tw.Flush()
}
