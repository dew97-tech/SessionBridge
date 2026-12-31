// Package googleauth signs a user in to Google from this computer, without a server of ours in
// between: the system browser, a loopback redirect, and PKCE (RFC 8252).
package googleauth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

// Scope lets the app see only the Drive files it created itself.
const Scope = "https://www.googleapis.com/auth/drive.file"

// ClientFile is the optional file in the config folder that holds an OAuth client of the user's own,
// exactly as the Google Cloud console offers it for download.
const ClientFile = "google-client.json"

const (
	callbackPath = "/google/callback"
	signInLimit  = 5 * time.Minute
)

var (
	ErrNoClient     = errors.New("this build has no Google client: put " + ClientFile + " in the SessionBridge config folder")
	ErrReconnect    = errors.New("Google no longer accepts the saved sign-in: connect Google Drive again")
	ErrDenied       = errors.New("Google sign-in was cancelled")
	ErrBlocked      = errors.New("Google sign-in was blocked by the administrator of this account")
	ErrMissingScope = errors.New("Google Drive access was not granted: tick the Google Drive box on the Google page")
	ErrTimeout      = errors.New("Google sign-in was not finished in time")
)

// Google's addresses. Variables only so tests can point them at a fake.
var (
	AuthURL   = "https://accounts.google.com/o/oauth2/v2/auth"
	TokenURL  = "https://oauth2.googleapis.com/token"
	RevokeURL = "https://oauth2.googleapis.com/revoke"
)

// Set in release builds: -ldflags "-X sessionbridge/internal/googleauth.clientID=… -X …clientSecret=…".
// Google does not treat the secret of a desktop client as confidential; PKCE protects the sign-in.
var clientID, clientSecret string

// Client identifies this app to Google. Backups made with one client ID are invisible to another.
type Client struct {
	ID     string
	Secret string
}

// LoadClient returns the user's own client from dir, or the one built into this program.
func LoadClient(dir string) (Client, error) {
	p := filepath.Join(dir, ClientFile)
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		if clientID == "" {
			return Client{}, ErrNoClient
		}
		return Client{ID: clientID, Secret: clientSecret}, nil
	}
	if err != nil {
		return Client{}, err
	}
	var f struct {
		Installed struct {
			ID     string `json:"client_id"`
			Secret string `json:"client_secret"`
		} `json:"installed"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return Client{}, fmt.Errorf("%s: %w", p, err)
	}
	if f.Installed.ID == "" {
		return Client{}, fmt.Errorf("%s is not a Google client of type \"Desktop app\"", p)
	}
	return Client{ID: f.Installed.ID, Secret: f.Installed.Secret}, nil
}

func (c Client) config(redirect string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     c.ID,
		ClientSecret: c.Secret,
		RedirectURL:  redirect,
		Scopes:       []string{Scope},
		Endpoint:     oauth2.Endpoint{AuthURL: AuthURL, TokenURL: TokenURL, AuthStyle: oauth2.AuthStyleInParams},
	}
}

func withHTTP(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: 30 * time.Second})
}

type callback struct{ code, err string }

// Connect runs one sign-in. open receives the Google page to show; it should open the user's own
// browser, where they are usually signed in already.
func (c Client) Connect(ctx context.Context, open func(pageURL string)) (*Source, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("wait for the Google sign-in: %w", err)
	}
	state, verifier := randomString(), oauth2.GenerateVerifier()
	got := make(chan callback, 1)
	srv := &http.Server{Handler: callbackHandler(ln.Addr().String(), state, got), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		// Let the closing page reach the browser first.
		stop, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(stop)
	}()

	conf := c.config("http://" + ln.Addr().String() + callbackPath)
	// "consent" makes Google send a refresh token also when the user allowed the app before.
	open(conf.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("prompt", "select_account consent")))

	limit := time.NewTimer(signInLimit)
	defer limit.Stop()
	var cb callback
	select {
	case cb = <-got:
	case <-limit.C:
		return nil, ErrTimeout
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	switch cb.err {
	case "":
	case "access_denied":
		return nil, ErrDenied
	case "admin_policy_enforced", "org_internal":
		return nil, ErrBlocked
	default:
		return nil, fmt.Errorf("Google refused the sign-in (%q)", cb.err)
	}

	tok, err := conf.Exchange(withHTTP(ctx), cb.code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, tokenError(err)
	}
	granted, _ := tok.Extra("scope").(string)
	if !slices.Contains(strings.Fields(granted), Scope) {
		return nil, ErrMissingScope
	}
	if tok.RefreshToken == "" {
		return nil, errors.New("Google sent no lasting sign-in: try to connect again")
	}
	return &Source{client: c, refresh: tok.RefreshToken, tok: tok}, nil
}

// callbackHandler accepts exactly one answer that carries our state. Anything else is ignored, so
// another page or program cannot end the sign-in or slip in its own account.
func callbackHandler(host, state string, got chan<- callback) http.Handler {
	var once sync.Once
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != http.MethodGet || r.URL.Path != callbackPath || r.Host != host ||
			subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 {
			http.Error(w, "Not a sign-in SessionBridge is waiting for.", http.StatusBadRequest)
			return
		}
		cb := callback{code: q.Get("code"), err: q.Get("error")}
		if cb.code == "" && cb.err == "" {
			cb.err = "no code"
		}
		title, text := "Almost done", "Go back to SessionBridge to finish. You can close this tab."
		if cb.err != "" {
			title, text = "Google Drive was not connected", "Go back to SessionBridge to try again. You can close this tab."
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'")
		fmt.Fprintf(w, `<!doctype html><html lang="en"><meta charset="utf-8"><title>%s</title>
<style>:root{color-scheme:light dark}body{font:16px/1.5 system-ui,sans-serif;max-width:32rem;margin:20vh auto;padding:0 1.5rem}</style>
<h1>%s</h1><p>%s</p></html>`, title, title, text)
		once.Do(func() { got <- cb })
	})
}

func randomString() string {
	var b [32]byte
	_, _ = rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// tokenError keeps Google's error code but not the response, which is noise to the user.
func tokenError(err error) error {
	var re *oauth2.RetrieveError
	if errors.As(err, &re) {
		if re.ErrorCode == "invalid_grant" {
			return ErrReconnect
		}
		if re.ErrorCode == "invalid_client" || re.ErrorCode == "unauthorized_client" {
			return fmt.Errorf("Google does not know this app's client (%s): check %s", re.ErrorCode, ClientFile)
		}
		if re.Response != nil {
			return fmt.Errorf("Google sign-in service answered %s %s", re.Response.Status, re.ErrorCode)
		}
	}
	return fmt.Errorf("reach Google's sign-in service: %w", err)
}

// Source hands out short-lived access tokens, which stay in memory only.
type Source struct {
	client  Client
	refresh string

	mu  sync.Mutex
	tok *oauth2.Token
}

// NewSource resumes a saved sign-in.
func (c Client) NewSource(refreshToken string) *Source {
	return &Source{client: c, refresh: refreshToken}
}

// RefreshToken is the lasting secret behind s. Keep it in the keyring and nowhere else.
func (s *Source) RefreshToken() string { return s.refresh }

// Token returns an access token that is valid now.
func (s *Source) Token(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.tok.Valid() {
		t, err := s.client.config("").TokenSource(withHTTP(ctx), &oauth2.Token{RefreshToken: s.refresh}).Token()
		if err != nil {
			return "", tokenError(err)
		}
		s.tok = t
	}
	return s.tok.AccessToken, nil
}

// Drop forgets an access token Google refused, so the next call to Token fetches another.
func (s *Source) Drop(accessToken string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tok != nil && s.tok.AccessToken == accessToken {
		s.tok = nil
	}
}

// Revoke ends the user's grant at Google. That signs out every computer that uses it.
func Revoke(ctx context.Context, refreshToken string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, RevokeURL, strings.NewReader(url.Values{"token": {refreshToken}}.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("reach Google to end the sign-in: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	var e struct {
		Error string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&e)
	if e.Error == "invalid_token" { // already ended
		return nil
	}
	return fmt.Errorf("Google did not end the sign-in (%s %s)", res.Status, e.Error)
}
