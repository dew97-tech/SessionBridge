package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"sessionbridge/internal/config"
	"sessionbridge/internal/gdrive"
	"sessionbridge/internal/googleauth"
	"sessionbridge/internal/googletest"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
)

const drivePass = "a long test passphrase"

// driveMachine is a computer with one Claude Code chat per id, set up for the fake Google client.
// HOME points at it until the next call; use the returned function to go back to it.
func driveMachine(t *testing.T, chats ...string) (*Service, func()) {
	t.Helper()
	home := t.TempDir()
	use := func() {
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
		t.Setenv("CLAUDE_CONFIG_DIR", "")
	}
	use()
	for _, id := range chats {
		writeFile(t, filepath.Join(home, ".claude", "projects", "-w-app", id+".jsonl"),
			`{"type":"user","cwd":"/w/app","message":{"content":"hello from `+id+`"}}`+"\n")
	}
	dir := filepath.Join(home, ".config", "sessionbridge")
	writeFile(t, filepath.Join(dir, googleauth.ClientFile),
		`{"installed":{"client_id":"`+googletest.Client.ID+`","client_secret":"`+googletest.Client.Secret+`"}}`)
	svc, err := New(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	svc.procsLister = func() ([]proc.Process, error) { return nil, nil }
	cfg := svc.Config()
	cfg.Dest = filepath.Join(home, "backups")
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return svc, use
}

func connectDrive(t *testing.T, svc *Service, pass string) {
	t.Helper()
	if _, err := svc.ConnectDrive(context.Background(), googletest.Browse); err != nil {
		t.Fatal(err)
	}
	if err := svc.UpdateSecrets(nil, nil, &pass); err != nil {
		t.Fatal(err)
	}
}

func TestDriveSyncBetweenTwoComputers(t *testing.T) {
	g := googletest.Start(t)
	keyring.MockInit()
	ctx := context.Background()

	a, useA := driveMachine(t, "chatA")
	connectDrive(t, a, drivePass)
	f, err := a.CreateDriveFolder(ctx, "Work")
	if err != nil {
		t.Fatal(err)
	}
	if info, err := a.UseDriveFolder(ctx, f.ID, nil); err != nil || info.Backups != 0 {
		t.Fatalf("use folder: %+v %v", info, err)
	}
	cfg := a.Config()
	cfg.PathMap = pathmap.Map{{Windows: `C:\Work`, Linux: "/w"}}
	if err := a.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	res, err := a.RunSync(ctx, SyncRequest{}, nil)
	if err != nil || !res.Pushed || res.PushedSessions != 1 || !strings.HasPrefix(res.PushedArchive, "Work/") {
		t.Fatalf("first sync: %+v %v", res, err)
	}
	st, err := a.SyncStatus(ctx)
	if err != nil || !st.InSync || st.RemoteHost != "Google Drive" || st.RemoteDir != "Work" || st.BackedUpStatus["claude-code:chatA"] != "synced" {
		t.Fatalf("status after sync: %+v %v", st, err)
	}
	loc, err := a.ListLocalArchives("")
	if err != nil || len(loc) != 1 {
		t.Fatalf("local archives: %+v %v", loc, err)
	}
	if loc = a.AnnotateLocalArchivesWithVPS(ctx, loc); !loc[0].OnVPS {
		t.Fatal("the uploaded archive is not recognised in Drive")
	}

	b, _ := driveMachine(t, "chatB")
	connectDrive(t, b, "a different long passphrase")
	folders, err := b.DriveFolders(ctx)
	if err != nil || len(folders) != 1 || folders[0].ID != f.ID {
		t.Fatalf("second computer sees %+v %v", folders, err)
	}
	if _, err := b.UseDriveFolder(ctx, f.ID, nil); !errors.Is(err, errWrongPassphrase) || b.Config().Remote.IsDrive() {
		t.Fatalf("wrong passphrase not noticed: %v", err)
	}
	wrong, right := "yet another passphrase", drivePass
	if _, err := b.UseDriveFolder(ctx, f.ID, &wrong); !errors.Is(err, errWrongPassphrase) || b.archivePassphrase() == wrong {
		t.Fatalf("wrong new passphrase: %v", err)
	}
	if info, err := b.UseDriveFolder(ctx, f.ID, &right); err != nil || info.Backups != 1 || info.Locked != 0 {
		t.Fatalf("right passphrase: %+v %v", info, err)
	}
	res, err = b.RunSync(ctx, SyncRequest{}, nil)
	if err != nil || res.PulledSessions != 1 || res.PushedSessions != 1 {
		t.Fatalf("second computer: %+v %v", res, err)
	}
	if len(b.Config().PathMap) != 1 {
		t.Fatal("folder pairs were not shared")
	}
	if _, err := b.localSession("claude-code:chatA"); err != nil {
		t.Fatalf("chat did not arrive: %v", err)
	}

	useA()
	if res, err = a.RunSync(ctx, SyncRequest{}, nil); err != nil || res.PulledSessions != 1 || res.Pushed {
		t.Fatalf("back on the first computer: %+v %+v %v", res, res.StatusBefore, err)
	}

	// Signed out at Google: said once, not at every automatic sync.
	g.SignOut()
	_, err = a.SyncStatus(ctx)
	if !errors.Is(err, googleauth.ErrReconnect) || FriendlyError(err).Summary != "Google Drive needs you to sign in again." {
		t.Fatalf("signed out: %v", err)
	}
	if a.DriveNotice(errors.New("offline")) != nil || a.DriveNotice(err) == nil || a.DriveNotice(err) != nil {
		t.Fatal("the sign-in notice must be shown exactly once")
	}
	if _, err := a.ConnectDrive(ctx, googletest.Browse); err != nil {
		t.Fatal(err)
	}
	if st, err := a.SyncStatus(ctx); err != nil || !st.InSync || a.State().DriveReported != "" {
		t.Fatalf("after signing in again: %+v %v", st, err)
	}
}

func TestDriveNeedsAccountFolderAndPassphrase(t *testing.T) {
	g := googletest.Start(t)
	keyring.MockInit()
	ctx := context.Background()
	svc, _ := driveMachine(t)

	if _, err := svc.DriveFolders(ctx); !errors.Is(err, errDriveNotConnected) {
		t.Fatalf("not connected: %v", err)
	}
	connectDrive(t, svc, "short")
	f, err := svc.CreateDriveFolder(ctx, "Personal")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UseDriveFolder(ctx, f.ID, nil); !errors.Is(err, errDrivePassphrase) || svc.Config().Remote.IsDrive() {
		t.Fatalf("short passphrase: %v", err)
	}
	long := drivePass
	if err := svc.UpdateSecrets(nil, nil, &long); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UseDriveFolder(ctx, "id-999", nil); !errors.Is(err, gdrive.ErrFolderMissing) {
		t.Fatalf("unknown folder: %v", err)
	}
	if _, err := svc.UseDriveFolder(ctx, f.ID, nil); err != nil {
		t.Fatal(err)
	}
	if st := svc.DriveStatus(); !st.Available || !st.Connected || !st.Active || st.TokenInFile || st.Email != "me@example.com" || st.FolderName != "Personal" {
		t.Fatalf("status %+v", st)
	}
	if _, err := svc.RenameRemoteFolder(ctx, "/x"); err == nil {
		t.Fatal("server folder rename ran for Google Drive")
	}

	// Another account must not take over silently: work chats would end up in a private Drive.
	g.Account = "other@example.com"
	if _, err := svc.ConnectDrive(ctx, googletest.Browse); err == nil || !strings.Contains(err.Error(), "other@example.com") {
		t.Fatalf("other account: %v", err)
	}
	if _, err := svc.DriveFolders(ctx); err != nil || svc.DriveStatus().Email != "me@example.com" {
		t.Fatalf("the first account was disturbed: %v", err)
	}

	// The token is in the keyring and in no file.
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(svc.ConfigPath()), "*.json*"))
	for _, p := range files {
		if b, _ := os.ReadFile(p); strings.Contains(string(b), "refresh-") || strings.Contains(string(b), "access-") {
			t.Errorf("%s holds a Google token", filepath.Base(p))
		}
	}
}

func TestDriveDisconnect(t *testing.T) {
	googletest.Start(t)
	keyring.MockInit()
	ctx := context.Background()
	setUp := func(svc *Service) string {
		connectDrive(t, svc, drivePass)
		l, err := svc.DriveFolders(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(l) == 0 {
			f, err := svc.CreateDriveFolder(ctx, "Work")
			if err != nil {
				t.Fatal(err)
			}
			l = append(l, *f)
		}
		if _, err := svc.UseDriveFolder(ctx, l[0].ID, nil); err != nil {
			t.Fatal(err)
		}
		return svc.Config().Remote.Drive.AccountID
	}
	a, _ := driveMachine(t)
	b, _ := driveMachine(t)
	id := setUp(a)
	// Both computers share the mock keyring, so b keeps its token in its file.
	keyring.MockInitWithError(errors.New("no keyring"))
	setUp(b)
	if !b.DriveStatus().TokenInFile {
		t.Fatal("status does not say that the token is in a file")
	}
	if st, err := os.Stat(config.SecretsPath(b.ConfigPath())); err != nil || st.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/' {
		t.Fatalf("secrets.json: %v %v", st, err)
	}
	reopened, err := New(b.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.DriveFolders(ctx); err != nil {
		t.Fatalf("saved sign-in after a restart: %v", err)
	}

	keyring.MockInit()
	if err := googleauth.SaveToKeyring(id, a.driveSource.RefreshToken()); err != nil {
		t.Fatal(err)
	}
	if err := a.DisconnectDrive(ctx, false); err != nil {
		t.Fatal(err)
	}
	if _, err := googleauth.LoadFromKeyring(id); !errors.Is(err, googleauth.ErrNotSaved) {
		t.Fatalf("token still in the keyring: %v", err)
	}
	if st := a.DriveStatus(); st.Connected || st.Active || a.Config().Remote.IsDrive() {
		t.Fatalf("still connected: %+v", st)
	}
	if _, err := b.DriveFolders(ctx); err != nil {
		t.Fatalf("disconnecting one computer signed out the other: %v", err)
	}

	setUp(a)
	if err := b.DisconnectDrive(ctx, true); err != nil {
		t.Fatal(err)
	}
	if b.secrets.DriveRefreshToken != "" {
		t.Fatal("token still in secrets.json")
	}
	if _, err := a.DriveFolders(ctx); !errors.Is(err, googleauth.ErrReconnect) {
		t.Fatalf("other computer after disconnecting everywhere: %v", err)
	}
}

func TestLockedKeyringIsReportedOnce(t *testing.T) {
	googletest.Start(t)
	keyring.MockInit()
	ctx := context.Background()
	svc, _ := driveMachine(t)
	connectDrive(t, svc, drivePass)
	f, err := svc.CreateDriveFolder(ctx, "Work")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UseDriveFolder(ctx, f.ID, nil); err != nil {
		t.Fatal(err)
	}
	tok, err := googleauth.LoadFromKeyring(svc.Config().Remote.Drive.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	// Every automatic run is a new process, which has to read the keyring again.
	run := func() (*Notice, error) {
		s, err := New(svc.ConfigPath())
		if err != nil {
			t.Fatal(err)
		}
		s.procsLister = svc.procsLister
		_, err = s.RunSync(ctx, SyncRequest{DryRun: true}, nil)
		return s.DriveNotice(err), err
	}
	lock := func() { keyring.MockInitWithError(errors.New("locked")) }
	unlock := func() {
		keyring.MockInit()
		if err := googleauth.SaveToKeyring(svc.Config().Remote.Drive.AccountID, tok); err != nil {
			t.Fatal(err)
		}
	}

	lock()
	n, err := run()
	if n == nil || !strings.Contains(n.Title, "keyring") || !errors.Is(err, googleauth.ErrKeyring) || errors.Is(err, googleauth.ErrReconnect) {
		t.Fatalf("first run with a locked keyring: %+v %v", n, err)
	}
	if n, err := run(); n != nil || err == nil {
		t.Fatalf("told twice: %+v %v", n, err)
	}
	unlock()
	if n, err := run(); n != nil || err != nil {
		t.Fatalf("after unlocking: %+v %v", n, err)
	}
	lock()
	if n, _ := run(); n == nil {
		t.Fatal("locked again later, but not told")
	}
	keyring.MockInit() // now readable, but the sign-in is gone: a different problem
	if n, _ := run(); n == nil || !strings.Contains(n.Title, "sign in again") {
		t.Fatalf("a different problem was not told: %+v", n)
	}
}

func TestStartingSignInAgainReplacesTheWaitingOne(t *testing.T) {
	googletest.Start(t)
	keyring.MockInit()
	svc, _ := driveMachine(t)
	waiting, first := make(chan struct{}), make(chan error, 1)
	go func() {
		_, err := svc.ConnectDrive(context.Background(), func(string) { close(waiting) })
		first <- err
	}()
	<-waiting
	if _, err := svc.ConnectDrive(context.Background(), googletest.Browse); err != nil {
		t.Fatal(err)
	}
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatalf("first sign-in: %v", err)
	}
}

func TestGeneratePassphrase(t *testing.T) {
	a, b := GeneratePassphrase(), GeneratePassphrase()
	if a == b || len(a) != 29 || len(a) < MinDrivePassphrase {
		t.Fatalf("%q %q", a, b)
	}
}

func TestDriveCleanReplacesTheStoredBackup(t *testing.T) {
	googletest.Start(t)
	keyring.MockInit()
	ctx := context.Background()
	svc, _ := driveMachine(t, "keep", "drop")
	connectDrive(t, svc, drivePass)
	f, err := svc.CreateDriveFolder(ctx, "Work")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UseDriveFolder(ctx, f.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RunSync(ctx, SyncRequest{Push: true}, nil); err != nil {
		t.Fatal(err)
	}
	l, err := svc.RemoteList(ctx)
	if err != nil || len(l) != 1 || len(l[0].Manifest.Sessions) != 2 {
		t.Fatalf("before: %+v %v", l, err)
	}
	if _, err := svc.CleanArchive(ctx, CleanArchiveRequest{RemoteName: l[0].Name, RemoveKeys: []string{"claude-code:drop"}, ReplaceRemote: true}, nil); err != nil {
		t.Fatal(err)
	}
	after, err := svc.RemoteList(ctx)
	if err != nil || len(after) != 1 || after[0].Name != l[0].Name || len(after[0].Manifest.Sessions) != 1 {
		t.Fatalf("after: %+v %v", after, err)
	}
}

// The base of a folder-mapping sync belongs to the place it was read from. Moving from a server to
// Google Drive must not make pairs that Drive never had look removed.
func TestMovingToDriveKeepsFolderPairs(t *testing.T) {
	googletest.Start(t)
	keyring.MockInit()
	ctx := context.Background()
	root := t.TempDir()
	host, port := startTestSFTP(t, root, "u", "pw")
	work := pathmap.Pair{Windows: `C:\Work`, Linux: "/w"}
	other := pathmap.Pair{Windows: `D:\Other`, Linux: "/other"}

	b, useB := driveMachine(t) // already uses Drive, with a pair of its own
	connectDrive(t, b, drivePass)
	f, err := b.CreateDriveFolder(ctx, "Work")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.UseDriveFolder(ctx, f.ID, nil); err != nil {
		t.Fatal(err)
	}
	cfg := b.Config()
	cfg.PathMap = pathmap.Map{other}
	if err := b.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SyncPathMap(ctx); err != nil {
		t.Fatal(err)
	}

	a, useA := driveMachine(t)
	pw, pass := "pw", drivePass
	if err := a.UpdateSecrets(&pw, nil, &pass); err != nil {
		t.Fatal(err)
	}
	cfg = a.Config()
	cfg.PathMap = pathmap.Map{work}
	cfg.Remote = config.RemoteConfig{Enabled: true, Protocol: config.ProtocolSFTP, Host: host, Port: port, User: "u", Auth: "password", RemoteDir: filepath.ToSlash(filepath.Join(root, "s"))}
	if err := a.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SyncPathMap(ctx); err != nil {
		t.Fatal(err)
	}
	connectDrive(t, a, drivePass)
	if _, err := a.UseDriveFolder(ctx, f.ID, nil); err != nil {
		t.Fatal(err)
	}
	res, err := a.SyncPathMap(ctx)
	if err != nil || len(res.Pairs) != 2 || len(a.Config().PathMap) != 2 {
		t.Fatalf("after moving to Drive: %+v %v", res, err)
	}

	// From here on edits and removals travel through Drive as they do through a server.
	cfg = a.Config()
	cfg.PathMap = pathmap.Map{work}
	if err := a.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SyncPathMap(ctx); err != nil {
		t.Fatal(err)
	}
	useB()
	if res, err := b.SyncPathMap(ctx); err != nil || len(res.Pairs) != 1 || res.Pairs[0] != work {
		t.Fatalf("removal did not travel: %+v %v", res, err)
	}
	useA()
}
