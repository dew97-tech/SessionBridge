package googleauth_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"sessionbridge/internal/googleauth"
	"sessionbridge/internal/googletest"
)

func TestConnectRefreshAndRevoke(t *testing.T) {
	googletest.Start(t)
	ctx := context.Background()
	src, err := googletest.Client.Connect(ctx, googletest.Browse)
	if err != nil {
		t.Fatal(err)
	}
	first, err := src.Token(ctx)
	if err != nil || first == "" || src.RefreshToken() == "" {
		t.Fatalf("token %q refresh %q err %v", first, src.RefreshToken(), err)
	}

	resumed := googletest.Client.NewSource(src.RefreshToken())
	a, err := resumed.Token(ctx)
	if err != nil || a == first {
		t.Fatalf("resumed sign-in: %q %v", a, err)
	}
	if b, _ := resumed.Token(ctx); b != a {
		t.Fatal("a valid access token was not reused")
	}
	resumed.Drop("something else")
	if b, _ := resumed.Token(ctx); b != a {
		t.Fatal("dropping another token must change nothing")
	}
	resumed.Drop(a)
	if b, err := resumed.Token(ctx); err != nil || b == a {
		t.Fatalf("refused token was handed out again: %v", err)
	}

	if err := googleauth.Revoke(ctx, src.RefreshToken()); err != nil {
		t.Fatal(err)
	}
	if err := googleauth.Revoke(ctx, src.RefreshToken()); err != nil {
		t.Fatalf("ending an ended sign-in: %v", err)
	}
	if _, err := googletest.Client.NewSource(src.RefreshToken()).Token(ctx); !errors.Is(err, googleauth.ErrReconnect) {
		t.Fatalf("after revoke: %v", err)
	}
}

func TestConnectRefusals(t *testing.T) {
	g := googletest.Start(t)
	for _, c := range []struct {
		name  string
		setup func()
		want  error
	}{
		{"cancelled", func() { g.Deny = "access_denied" }, googleauth.ErrDenied},
		{"administrator", func() { g.Deny = "admin_policy_enforced" }, googleauth.ErrBlocked},
		{"box not ticked", func() { g.Scope = "openid" }, googleauth.ErrMissingScope},
	} {
		c.setup()
		if _, err := googletest.Client.Connect(context.Background(), googletest.Browse); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	g.Scope = ""
	if _, err := (googleauth.Client{ID: googletest.Client.ID, Secret: "wrong"}).Connect(context.Background(), googletest.Browse); err == nil || strings.Contains(err.Error(), "wrong") {
		t.Errorf("wrong secret: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if _, err := googletest.Client.Connect(ctx, func(string) { cancel() }); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped by the user: %v", err)
	}
}

// Another page or program must not be able to end the sign-in or slip in its own code.
func TestCallbackIgnoresForgedAnswers(t *testing.T) {
	googletest.Start(t)
	statuses := make(chan int, 4)
	src, err := googletest.Client.Connect(context.Background(), func(page string) {
		go func() {
			u, _ := url.Parse(page)
			back := u.Query().Get("redirect_uri")
			for _, forged := range []string{
				back + "?code=evil&state=guess",
				back + "?error=access_denied",
				strings.Replace(back, "/google/callback", "/", 1) + "?code=evil&state=" + u.Query().Get("state"),
			} {
				res, err := http.Get(forged)
				if err != nil {
					statuses <- 0
					continue
				}
				_ = res.Body.Close()
				statuses <- res.StatusCode
			}
			req, _ := http.NewRequest(http.MethodGet, back+"?code=evil&state="+u.Query().Get("state"), nil)
			req.Host = "attacker.example"
			res, err := http.DefaultClient.Do(req)
			if err == nil {
				_ = res.Body.Close()
				statuses <- res.StatusCode
			} else {
				statuses <- 0
			}
			googletest.Browse(page)
		}()
	})
	if err != nil {
		t.Fatal(err)
	}
	for range 4 {
		if s := <-statuses; s != http.StatusBadRequest {
			t.Errorf("forged answer got status %d", s)
		}
	}
	if _, err := src.Token(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestLoadClient(t *testing.T) {
	dir := t.TempDir()
	if _, err := googleauth.LoadClient(dir); !errors.Is(err, googleauth.ErrNoClient) {
		t.Fatalf("no client anywhere: %v", err)
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(dir, googleauth.ClientFile), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"installed":{"client_id":"id.apps","client_secret":"s","redirect_uris":["http://localhost"]}}`)
	if c, err := googleauth.LoadClient(dir); err != nil || c.ID != "id.apps" || c.Secret != "s" {
		t.Fatalf("downloaded client: %+v %v", c, err)
	}
	for _, bad := range []string{`{"web":{"client_id":"x"}}`, `not json`} {
		write(bad)
		if _, err := googleauth.LoadClient(dir); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestKeyring(t *testing.T) {
	keyring.MockInit()
	if _, err := googleauth.LoadFromKeyring("acc"); !errors.Is(err, googleauth.ErrNotSaved) {
		t.Fatalf("empty keyring: %v", err)
	}
	if err := googleauth.SaveToKeyring("acc", "tok"); err != nil {
		t.Fatal(err)
	}
	if v, err := googleauth.LoadFromKeyring("acc"); err != nil || v != "tok" {
		t.Fatalf("%q %v", v, err)
	}
	if err := googleauth.DeleteFromKeyring("acc"); err != nil {
		t.Fatal(err)
	}
	if err := googleauth.DeleteFromKeyring("acc"); err != nil {
		t.Fatalf("deleting nothing: %v", err)
	}
}
