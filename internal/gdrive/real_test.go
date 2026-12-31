//go:build google

package gdrive_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/browser"
	"sessionbridge/internal/gdrive"
	"sessionbridge/internal/googleauth"
	"sessionbridge/internal/pathmap"
)

// TestRealGoogle checks against Google itself what the fake only assumes. It needs a person: sign in
// twice in the browser, with the same account. SB_GOOGLE_CLIENT_DIR is a folder with google-client.json.
//
//	SB_GOOGLE_CLIENT_DIR=~/.config/sessionbridge go test -tags google -run TestRealGoogle -v -timeout 15m ./internal/gdrive
func TestRealGoogle(t *testing.T) {
	client, err := googleauth.LoadClient(os.Getenv("SB_GOOGLE_CLIENT_DIR"))
	if err != nil {
		t.Fatal(err)
	}
	signIn := func(who string) *googleauth.Source {
		t.Helper()
		src, err := client.Connect(ctx, func(page string) {
			fmt.Printf("\n%s: sign in at\n%s\n\n", who, page)
			_ = browser.Open(page)
		})
		if err != nil {
			t.Fatal(err)
		}
		return src
	}
	must := func(what string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		t.Logf("ok  %s", what)
	}

	a := signIn("computer A")
	accA, err := gdrive.New(a, gdrive.Options{}).Account(ctx)
	must("account and storage are readable with drive.file", err)
	folder, err := gdrive.New(a, gdrive.Options{}).CreateFolder(ctx, "test "+time.Now().Format("2006-01-02 15.04.05"))
	must("folder made with an ID chosen beforehand", err)
	opt := gdrive.Options{FolderID: folder.ID, FolderName: folder.Name, Passphrase: pass}
	storeA := gdrive.New(a, opt)
	tr, err := storeA.TestConnection(ctx)
	must("folder opens", err)
	if !tr.Writable {
		t.Fatal("the folder is not writable")
	}
	arch := makeArchive(t, "real", time.Now(), 9<<20, "k1") // more than one part
	_, err = storeA.Upload(ctx, arch, nil)
	must("backup uploaded in parts, and Google's hash agrees", err)
	name := filepath.Base(arch) + ".enc"
	defer func() {
		_ = storeA.Delete(ctx, name)
		t.Logf("test folder %q stays in SessionBridge/ in the Drive; remove it by hand", folder.Name)
	}()
	must("path map written", storeA.WritePathMap(ctx, pathmap.Map{{Windows: `C:\x`, Linux: "/x"}}))

	b := signIn("computer B")
	accB, err := gdrive.New(b, gdrive.Options{}).Account(ctx)
	must("second sign-in", err)
	if accA.ID != accB.ID {
		t.Fatalf("sign in twice with the same account, not %s and %s", accA.Email, accB.Email)
	}
	seen, err := gdrive.New(b, gdrive.Options{}).Folders(ctx)
	must("folders listed", err)
	found := false
	for _, f := range seen {
		found = found || f.ID == folder.ID
	}
	if !found {
		t.Fatal("computer B does not see the folder computer A made: the design does not work like this")
	}
	storeB := gdrive.New(b, opt)
	l, err := storeB.List(ctx, "")
	must("backups listed", err)
	if len(l) != 1 || l[0].Name != name || l[0].Manifest == nil {
		t.Fatalf("computer B sees %+v", l)
	}
	got, err := storeB.Download(ctx, name, t.TempDir(), nil)
	must("backup downloaded on computer B", err)
	_, err = archive.Verify(got)
	must("backup is intact", err)
	m, _, err := storeB.ReadPathMap(ctx)
	must("path map read", err)
	if len(m) != 1 {
		t.Fatalf("path map %+v", m)
	}
}
