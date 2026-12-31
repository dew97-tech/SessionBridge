package gdrive_test

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/gdrive"
	"sessionbridge/internal/googleauth"
	"sessionbridge/internal/googletest"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/progress"
)

const pass = "a long test passphrase"

var ctx = context.Background()

func signIn(t *testing.T) *googleauth.Source {
	t.Helper()
	src, err := googletest.Client.Connect(ctx, googletest.Browse)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

// setup returns a fake Google with one backup folder, and a client for it.
func setup(t *testing.T) (*googletest.Google, *gdrive.Client, func(change func(*gdrive.Options)) *gdrive.Client) {
	t.Helper()
	gdrive.Quick(t, 256<<10)
	g := googletest.Start(t)
	src := signIn(t)
	f, err := gdrive.New(src, gdrive.Options{}).CreateFolder(ctx, "Work")
	if err != nil {
		t.Fatal(err)
	}
	with := func(change func(*gdrive.Options)) *gdrive.Client {
		opt := gdrive.Options{FolderID: f.ID, FolderName: f.Name, Passphrase: pass}
		if change != nil {
			change(&opt)
		}
		return gdrive.New(src, opt)
	}
	return g, with(nil), with
}

// makeArchive writes an archive of size random bytes that holds the given chats.
func makeArchive(t *testing.T, name string, created time.Time, size int, chats ...string) string {
	t.Helper()
	stage := t.TempDir()
	p := filepath.Join(stage, "p", "r", "secret-plan.txt")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	content := make([]byte, size)
	_, _ = rand.Read(content)
	if err := os.WriteFile(p, content, 0o600); err != nil {
		t.Fatal(err)
	}
	sz, h, _ := archive.HashFile(p)
	m := &archive.Manifest{
		Format: archive.Format, CreatedUTC: created.UTC(), Host: "secret-host", OS: "linux",
		Files: []archive.FileEntry{{Path: "p/r/secret-plan.txt", Size: sz, SHA256: h, Kind: archive.KindFile, ModTime: created.UTC()}},
	}
	for _, c := range chats {
		m.Sessions = append(m.Sessions, archive.SessionEntry{Key: c, Title: "secret-title", Updated: created.UTC(), Files: []string{"p/r/secret-plan.txt"}})
	}
	out := filepath.Join(t.TempDir(), name+archive.Ext)
	if err := archive.Write(out, stage, m); err != nil {
		t.Fatal(err)
	}
	return out
}

func liveFiles(g *googletest.Google, kind string) (n int) {
	g.Lock()
	defer g.Unlock()
	for _, f := range g.Files {
		if !f.Trashed && f.Props["sb_kind"] == kind {
			n++
		}
	}
	return n
}

func intercept(g *googletest.Google, fn func(w http.ResponseWriter, r *http.Request) bool) {
	g.Lock()
	defer g.Unlock()
	g.Intercept = fn
}

func TestBackupAndRestoreRoundTrip(t *testing.T) {
	g, c, with := setup(t)
	arch := makeArchive(t, "2026-12-31_secret-host-linux_1-chat", time.Now(), 900<<10, "k1")

	var last progress.Event
	where, err := c.Upload(ctx, arch, func(ev progress.Event) { last = ev })
	if err != nil {
		t.Fatal(err)
	}
	if want := "Work/" + filepath.Base(arch) + ".enc"; where != want {
		t.Fatalf("stored as %q, want %q", where, want)
	}
	if last.Stage != "Uploading" || last.BytesDone != last.BytesTotal || last.BytesTotal == 0 {
		t.Fatalf("last progress: %+v", last)
	}

	// Google must not learn anything about the chats.
	for _, f := range g.Files {
		all := f.Name + string(f.Content)
		for k, v := range f.Props {
			all += k + v
		}
		for _, s := range []string{"secret-", "manifest"} {
			if strings.Contains(all, s) {
				t.Errorf("%s shows %q to Google", f.Name, s)
			}
		}
	}

	cache := t.TempDir()
	list, err := c.List(ctx, cache)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %+v %v", list, err)
	}
	if a := list[0]; a.Name != filepath.Base(arch)+".enc" || !a.Encrypted || a.Locked || a.Manifest == nil || a.Manifest.Host != "secret-host" {
		t.Fatalf("listed as %+v", a)
	}
	got, err := c.Download(ctx, list[0].Name, cache, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m, err := archive.Verify(got); err != nil || len(m.Files) != 1 || filepath.Base(got) != filepath.Base(arch) {
		t.Fatalf("restored %s: %v", got, err)
	}

	wrong := with(func(o *gdrive.Options) { o.Passphrase = "another long passphrase" })
	l, err := wrong.List(ctx, t.TempDir())
	if err != nil || len(l) != 1 || !l[0].Locked || l[0].Manifest != nil || strings.Contains(l[0].Name, "secret") {
		t.Fatalf("wrong passphrase: %+v %v", l, err)
	}
	if _, err := wrong.Download(ctx, l[0].Name, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "wrong passphrase") {
		t.Fatalf("wrong passphrase: %v", err)
	}

	// The same archive again replaces its older copy.
	if _, err := c.Upload(ctx, arch, nil); err != nil {
		t.Fatal(err)
	}
	if n := liveFiles(g, "archive"); n != 1 {
		t.Fatalf("%d copies of one archive", n)
	}
	if err := c.Delete(ctx, filepath.Base(arch)+".enc"); err != nil {
		t.Fatal(err)
	}
	if l, err := c.List(ctx, cache); err != nil || len(l) != 0 || liveFiles(g, "index") != 0 {
		t.Fatalf("after delete: %+v %v", l, err)
	}
	if err := c.Delete(ctx, "../x"); err == nil {
		t.Fatal("accepted a name with a path")
	}
}

func TestUploadSurvivesFailures(t *testing.T) {
	arch := makeArchive(t, "a", time.Now(), 1<<20, "k1")
	drop := func(w http.ResponseWriter) { // the connection breaks without an answer
		if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
			_ = conn.Close()
		}
	}
	isPart := func(r *http.Request) bool {
		return r.Method == http.MethodPut && !strings.HasPrefix(r.Header.Get("Content-Range"), "bytes */")
	}
	for name, fail := range map[string]func(g *googletest.Google, n int32, w http.ResponseWriter, r *http.Request) bool{
		"server error on the second part": func(_ *googletest.Google, n int32, w http.ResponseWriter, r *http.Request) bool {
			if n == 2 {
				googletest.Refuse(w, 503, "backendError")
			}
			return n == 2
		},
		"connection lost": func(_ *googletest.Google, n int32, w http.ResponseWriter, r *http.Request) bool {
			if n == 2 || n == 3 {
				drop(w)
				return true
			}
			return false
		},
		"rate limit": func(_ *googletest.Google, n int32, w http.ResponseWriter, r *http.Request) bool {
			if n <= 2 {
				googletest.Refuse(w, 403, "userRateLimitExceeded")
			}
			return n <= 2
		},
		"upload forgotten": func(_ *googletest.Google, n int32, w http.ResponseWriter, r *http.Request) bool {
			if n == 3 {
				googletest.Refuse(w, 404, "notFound")
			}
			return n == 3
		},
		"access token expires": func(g *googletest.Google, n int32, w http.ResponseWriter, r *http.Request) bool {
			if n == 2 {
				g.ExpireAccess()
			}
			return false
		},
	} {
		t.Run(name, func(t *testing.T) {
			g, c, _ := setup(t)
			var n atomic.Int32
			intercept(g, func(w http.ResponseWriter, r *http.Request) bool {
				return isPart(r) && fail(g, n.Add(1), w, r)
			})
			if _, err := c.Upload(ctx, arch, nil); err != nil {
				t.Fatal(err)
			}
			intercept(g, nil)
			l, err := c.List(ctx, "")
			if err != nil || len(l) != 1 {
				t.Fatalf("list: %+v %v", l, err)
			}
			if _, err := c.Download(ctx, l[0].Name, t.TempDir(), nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// The upload finishes at Google but the answer never arrives: the repeat must not make a second copy.
func TestLostAnswerMakesNoDuplicate(t *testing.T) {
	g, c, _ := setup(t)
	var once sync.Once
	var first string // the upload whose answer is lost, and whose address is gone afterwards
	intercept(g, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodPut {
			return false
		}
		once.Do(func() {
			first = r.URL.RawQuery
			body := httptest.NewRecorder()
			g.Lock()
			g.Intercept = nil
			g.Unlock()
			g.ServeHTTP(body, r)
		})
		if r.URL.RawQuery != first {
			return false
		}
		googletest.Refuse(w, http.StatusNotFound, "notFound")
		return true
	})
	if _, err := c.Upload(ctx, makeArchive(t, "small", time.Now(), 100, "k1"), nil); err != nil {
		t.Fatal(err)
	}
	if n := liveFiles(g, "archive"); n != 1 {
		t.Fatalf("%d archives after a lost answer", n)
	}
}

func TestStoppedUploadLeavesNothingListed(t *testing.T) {
	g, c, _ := setup(t)
	arch := makeArchive(t, "a", time.Now(), 1<<20, "k1")
	stop, cancel := context.WithCancel(ctx)
	defer cancel()
	_, err := c.Upload(stop, arch, func(ev progress.Event) {
		if ev.Stage == "Uploading" && ev.BytesDone > 0 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("stopped: %v", err)
	}
	if l, err := c.List(ctx, ""); err != nil || len(l) != 0 || liveFiles(g, "archive") != 0 {
		t.Fatalf("left behind: %+v %v", l, err)
	}

	// An archive another computer never finished stays hidden, and goes once it is a day old.
	f := func(id string, age time.Duration) *googletest.File {
		return &googletest.File{ID: id, Name: id, Content: []byte("x"), Created: time.Now().Add(-age), Props: map[string]string{"sb_kind": "archive", "sb_set": id}}
	}
	g.Lock()
	var folder string
	for id, x := range g.Files {
		if x.Props["sb_kind"] == "folder" {
			folder = id
		}
	}
	for _, x := range []*googletest.File{f("fresh", time.Hour), f("old", 25*time.Hour)} {
		g.Adopt(x, g.Files[folder])
	}
	g.Unlock()
	if l, err := c.List(ctx, ""); err != nil || len(l) != 0 {
		t.Fatalf("unfinished backups are listed: %+v %v", l, err)
	}
	if _, err := c.Upload(ctx, arch, nil); err != nil {
		t.Fatal(err)
	}
	if !g.Files["old"].Trashed || g.Files["fresh"].Trashed {
		t.Fatalf("old trashed=%v fresh trashed=%v", g.Files["old"].Trashed, g.Files["fresh"].Trashed)
	}
}

func TestChangedArchiveIsRefused(t *testing.T) {
	g, c, _ := setup(t)
	if _, err := c.Upload(ctx, makeArchive(t, "a", time.Now(), 1000, "k1"), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Upload(ctx, makeArchive(t, "b", time.Now(), 1000, "k1"), nil); err != nil {
		t.Fatal(err)
	}
	// Someone with access to the Drive puts one valid archive in the place of the other.
	var files []*googletest.File
	for _, f := range g.Files {
		if f.Props["sb_kind"] == "archive" {
			files = append(files, f)
		}
	}
	files[0].Content, files[1].Content = files[1].Content, files[0].Content
	for _, n := range []string{"a", "b"} {
		dir := t.TempDir()
		if _, err := c.Download(ctx, n+archive.Ext+".enc", dir, nil); err == nil {
			t.Fatalf("%s: a swapped archive was accepted", n)
		}
		if left, _ := filepath.Glob(filepath.Join(dir, "*.partial")); len(left) > 0 {
			t.Fatalf("left behind: %v", left)
		}
	}
}

func TestDownloadGoesOnAfterABreak(t *testing.T) {
	g, c, _ := setup(t)
	arch := makeArchive(t, "a", time.Now(), 700<<10, "k1")
	if _, err := c.Upload(ctx, arch, nil); err != nil {
		t.Fatal(err)
	}
	var ranges []string
	var broken atomic.Bool
	intercept(g, func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Query().Get("alt") != "media" {
			return false
		}
		g.Lock()
		f := g.Files[strings.TrimPrefix(r.URL.Path, "/drive/v3/files/")]
		if f.Props["sb_kind"] == "archive" {
			ranges = append(ranges, r.Header.Get("Range"))
		}
		g.Unlock()
		if f.Props["sb_kind"] != "archive" || broken.Swap(true) {
			return false
		}
		w.Header().Set("Content-Length", "99999999")
		_, _ = w.Write(f.Content[:300<<10])
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	})
	if _, err := c.Download(ctx, "a"+archive.Ext+".enc", t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}
	if len(ranges) != 2 || ranges[0] != "" || !strings.HasPrefix(ranges[1], "bytes=") {
		t.Fatalf("requested ranges %q", ranges)
	}
}

func TestRetentionKeepsTheOnlyCopyOfAChat(t *testing.T) {
	g, _, with := setup(t)
	c := with(func(o *gdrive.Options) { o.KeepLast = 1 })
	now := time.Now()
	for i, a := range []struct {
		name  string
		chats []string
	}{{"1", []string{"only-here"}}, {"2", []string{"k"}}, {"3", []string{"k"}}} {
		if _, err := c.Upload(ctx, makeArchive(t, a.name, now.Add(time.Duration(i)*time.Hour), 100, a.chats...), nil); err != nil {
			t.Fatal(err)
		}
	}
	l, err := c.List(ctx, "")
	if err != nil || len(l) != 2 || l[0].Name != "3.tar.zst.enc" || l[1].Name != "1.tar.zst.enc" {
		t.Fatalf("kept %+v %v", l, err)
	}
	if liveFiles(g, "index") != 2 {
		t.Fatal("an index was left without its archive")
	}
}

// Two computers with the same host name can back up different chats in the same minute.
func TestSameNameFromAnotherComputerIsKept(t *testing.T) {
	_, c, _ := setup(t)
	now := time.Now()
	for _, chat := range []string{"theirs", "mine"} {
		if _, err := c.Upload(ctx, makeArchive(t, "same", now, 100, chat), nil); err != nil {
			t.Fatal(err)
		}
	}
	l, err := c.List(ctx, "")
	if err != nil || len(l) != 2 || l[0].Name == l[1].Name || l[0].Manifest.Sessions[0].Key == l[1].Manifest.Sessions[0].Key {
		t.Fatalf("listed %+v %v", l, err)
	}
	for _, a := range l {
		p, err := c.Download(ctx, a.Name, t.TempDir(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if m, err := archive.ReadManifest(p); err != nil || m.Sessions[0].Key != a.Manifest.Sessions[0].Key {
			t.Fatalf("%s opened the wrong backup", a.Name)
		}
	}
}

func TestFolders(t *testing.T) {
	g, c, with := setup(t)
	if _, err := c.CreateFolder(ctx, " work "); err == nil {
		t.Fatal("made a second folder with the same name")
	}
	for _, bad := range []string{"", "  ", "a\nb", strings.Repeat("x", 101)} {
		if _, err := c.CreateFolder(ctx, bad); err == nil {
			t.Errorf("accepted folder name %q", bad)
		}
	}
	if _, err := c.CreateFolder(ctx, "It's \\ mine"); err != nil {
		t.Fatal(err)
	}
	l, err := c.Folders(ctx)
	if err != nil || len(l) != 2 || l[1].Name != "Work" {
		t.Fatalf("folders %+v %v", l, err)
	}
	if n := liveFiles(g, "root"); n != 1 {
		t.Fatalf("%d top folders", n)
	}

	tr, err := c.TestConnection(ctx)
	if err != nil || !tr.Writable || tr.RemoteDir != "Work" || tr.ClockAhead > 2 || tr.ClockAhead < -2 {
		t.Fatalf("test: %+v %v", tr, err)
	}

	for _, id := range []string{"nope", "x' or name = 'y", ""} {
		if _, err := with(func(o *gdrive.Options) { o.FolderID = id }).List(ctx, ""); id != "nope" && err == nil {
			t.Errorf("accepted folder id %q", id)
		}
	}
	g.Files[l[1].ID].Trashed = true
	if _, err := c.TestConnection(ctx); !errors.Is(err, gdrive.ErrFolderMissing) {
		t.Fatalf("folder in the trash: %v", err)
	}
	if _, err := c.Upload(ctx, makeArchive(t, "a", time.Now(), 10), nil); !errors.Is(err, gdrive.ErrFolderMissing) {
		t.Fatalf("upload into a trashed folder: %v", err)
	}
}

func TestOtherAccountSeesNothing(t *testing.T) {
	g, c, _ := setup(t)
	if _, err := c.Upload(ctx, makeArchive(t, "a", time.Now(), 10, "k"), nil); err != nil {
		t.Fatal(err)
	}
	mine, _ := c.Folders(ctx)
	g.Account = "someone@example.com"
	other := gdrive.New(signIn(t), gdrive.Options{FolderID: mine[0].ID, Passphrase: pass})
	if l, err := other.Folders(ctx); err != nil || len(l) != 0 {
		t.Fatalf("another account sees %+v %v", l, err)
	}
	if _, err := other.OpenFolder(ctx, mine[0].ID); !errors.Is(err, gdrive.ErrFolderMissing) {
		t.Fatalf("another account opened the folder: %v", err)
	}
	a, _ := c.Account(ctx)
	b, _ := other.Account(ctx)
	if a.Email != "me@example.com" || b.Email != "someone@example.com" || a.ID == b.ID {
		t.Fatalf("accounts %+v %+v", a, b)
	}
}

func TestClearProblems(t *testing.T) {
	g, c, _ := setup(t)
	arch := makeArchive(t, "a", time.Now(), 200<<10, "k")
	g.Limit = 1000
	if _, err := c.Upload(ctx, arch, nil); !errors.Is(err, gdrive.ErrFull) || liveFiles(g, "archive") != 0 {
		t.Fatalf("full drive: %v", err)
	}
	g.Limit = 0
	var calls atomic.Int32
	intercept(g, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/upload") {
			calls.Add(1)
			googletest.Refuse(w, 403, "storageQuotaExceeded")
			return true
		}
		return false
	})
	if _, err := c.Upload(ctx, arch, nil); !errors.Is(err, gdrive.ErrFull) || calls.Load() != 1 {
		t.Fatalf("quota refused %d times: %v", calls.Load(), err)
	}

	// A lost connection must not put the upload address, which works like a password, into the error.
	intercept(g, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodPut {
			return false
		}
		panic(http.ErrAbortHandler)
	})
	if _, err := c.Upload(ctx, arch, nil); err == nil || strings.Contains(err.Error(), "upload_id") {
		t.Fatalf("lost connection: %v", err)
	}

	calls.Store(0)
	intercept(g, func(w http.ResponseWriter, r *http.Request) bool {
		calls.Add(1)
		googletest.Refuse(w, 500, "backendError")
		return true
	})
	if _, err := c.List(ctx, ""); err == nil || calls.Load() != 5 {
		t.Fatalf("gave up after %d attempts: %v", calls.Load(), err)
	}
	intercept(g, nil)

	g.SignOut()
	if _, err := c.List(ctx, ""); !errors.Is(err, googleauth.ErrReconnect) {
		t.Fatalf("signed out: %v", err)
	}
}

func TestPathMap(t *testing.T) {
	g, c, _ := setup(t)
	if m, stale, err := c.ReadPathMap(ctx); m != nil || stale || err != nil {
		t.Fatalf("none yet: %+v %v %v", m, stale, err)
	}
	want := pathmap.Map{{Windows: `D:\Secret`, Linux: "/home/secret"}}
	for range 2 {
		if err := c.WritePathMap(ctx, want); err != nil {
			t.Fatal(err)
		}
	}
	if m, stale, err := c.ReadPathMap(ctx); err != nil || stale || len(m) != 1 || m[0] != want[0] {
		t.Fatalf("read back %+v %v %v", m, stale, err)
	}
	if n := liveFiles(g, "pathmap"); n != 1 {
		t.Fatalf("%d path maps", n)
	}
}
