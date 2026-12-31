// Package googletest is a small stand-in for Google sign-in and Google Drive on loopback, for tests.
// It enforces what the real services enforce and the app relies on: PKCE, one-time codes, and that an
// app sees only files its own client created, in the account that signed in.
package googletest

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"sessionbridge/internal/gdrive"
	"sessionbridge/internal/googleauth"
)

// Client is the OAuth client the fake knows.
var Client = googleauth.Client{ID: "test-client", Secret: "test-secret"}

const driveScope = "https://www.googleapis.com/auth/drive.file"

// File is one stored file or folder.
type File struct {
	ID, Name, Mime string
	Parents        []string
	Props          map[string]string
	Content        []byte
	Created        time.Time
	Trashed        bool
	Shared         bool
	owner, client  string
}

type grant struct{ account, client, challenge, redirect, scope string }

type session struct {
	meta  File
	total int64
	data  []byte
}

// Google is the running fake. Its fields may be changed between requests, under Lock.
type Google struct {
	sync.Mutex
	URL     string
	Account string // who signs in at the next sign-in, as "name@example.com"
	Deny    string // makes the next sign-in answer with this error
	Scope   string // what the user grants; the Drive scope when empty
	Limit   int64  // storage quota in bytes; 0 is unlimited
	Files   map[string]*File

	// Intercept runs before every request. Returning true means it wrote the answer.
	Intercept func(w http.ResponseWriter, r *http.Request) bool

	codes    map[string]grant
	refresh  map[string]grant
	access   map[string]grant
	sessions map[string]*session
	n        int
}

// Start runs the fake until the test ends and points the app at it.
func Start(t testing.TB) *Google {
	t.Helper()
	g := &Google{
		Account: "me@example.com", Files: map[string]*File{},
		codes: map[string]grant{}, refresh: map[string]grant{}, access: map[string]grant{}, sessions: map[string]*session{},
	}
	srv := httptest.NewServer(g)
	g.URL = srv.URL
	old := []string{googleauth.AuthURL, googleauth.TokenURL, googleauth.RevokeURL, gdrive.APIURL, gdrive.UploadURL}
	googleauth.AuthURL, googleauth.TokenURL, googleauth.RevokeURL = g.URL+"/auth", g.URL+"/token", g.URL+"/revoke"
	gdrive.APIURL, gdrive.UploadURL = g.URL+"/drive/v3", g.URL+"/upload/drive/v3"
	t.Cleanup(func() {
		srv.Close()
		googleauth.AuthURL, googleauth.TokenURL, googleauth.RevokeURL, gdrive.APIURL, gdrive.UploadURL = old[0], old[1], old[2], old[3], old[4]
	})
	return g
}

// Browse plays the user's browser: it follows the sign-in page back to the app.
func Browse(page string) {
	go func() {
		if res, err := http.Get(page); err == nil {
			_, _ = io.Copy(io.Discard, res.Body)
			_ = res.Body.Close()
		}
	}()
}

// SignOut makes Google refuse every sign-in it handed out, as after a password change.
func (g *Google) SignOut() {
	g.Lock()
	defer g.Unlock()
	clear(g.refresh)
	clear(g.access)
}

// ExpireAccess makes access tokens stop working while the sign-in itself stays valid.
func (g *Google) ExpireAccess() {
	g.Lock()
	defer g.Unlock()
	clear(g.access)
}

func (g *Google) next(prefix string) string {
	g.n++
	return fmt.Sprintf("%s-%d", prefix, g.n)
}

func (g *Google) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.Lock()
	hook := g.Intercept
	g.Unlock()
	if hook != nil && hook(w, r) {
		return
	}
	g.Lock()
	defer g.Unlock()
	switch r.URL.Path {
	case "/auth":
		g.serveAuth(w, r)
	case "/token":
		g.serveToken(w, r)
	case "/revoke":
		g.serveRevoke(w, r)
	default:
		g.serveDrive(w, r)
	}
}

func (g *Google) serveAuth(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	back, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || back.Hostname() != "127.0.0.1" || q.Get("client_id") != Client.ID || q.Get("response_type") != "code" ||
		q.Get("code_challenge_method") != "S256" || q.Get("access_type") != "offline" || q.Get("scope") != driveScope {
		http.Error(w, "bad sign-in request", http.StatusBadRequest)
		return
	}
	answer := url.Values{"state": {q.Get("state")}}
	if g.Deny != "" {
		answer.Set("error", g.Deny)
		g.Deny = ""
	} else {
		scope := g.Scope
		if scope == "" {
			scope = driveScope
		}
		code := g.next("code")
		g.codes[code] = grant{g.Account, Client.ID, q.Get("code_challenge"), q.Get("redirect_uri"), scope}
		answer.Set("code", code)
	}
	back.RawQuery = answer.Encode()
	http.Redirect(w, r, back.String(), http.StatusFound)
}

func (g *Google) serveToken(w http.ResponseWriter, r *http.Request) {
	refuse := func(code string) { writeJSON(w, http.StatusBadRequest, map[string]string{"error": code}) }
	if r.PostFormValue("client_id") != Client.ID || r.PostFormValue("client_secret") != Client.Secret {
		refuse("invalid_client")
		return
	}
	out := map[string]any{"token_type": "Bearer", "expires_in": 3600}
	var gr grant
	switch r.PostFormValue("grant_type") {
	case "authorization_code":
		code := r.PostFormValue("code")
		var ok bool
		gr, ok = g.codes[code]
		delete(g.codes, code)
		sum := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
		if !ok || base64.RawURLEncoding.EncodeToString(sum[:]) != gr.challenge || r.PostFormValue("redirect_uri") != gr.redirect {
			refuse("invalid_grant")
			return
		}
		rt := g.next("refresh")
		g.refresh[rt] = gr
		out["refresh_token"] = rt
	case "refresh_token":
		var ok bool
		if gr, ok = g.refresh[r.PostFormValue("refresh_token")]; !ok {
			refuse("invalid_grant")
			return
		}
	default:
		refuse("unsupported_grant_type")
		return
	}
	at := g.next("access")
	g.access[at] = gr
	out["access_token"], out["scope"] = at, gr.scope
	writeJSON(w, http.StatusOK, out)
}

// Like Google, revoking ends the grant of that account for the whole app.
func (g *Google) serveRevoke(w http.ResponseWriter, r *http.Request) {
	gr, ok := g.refresh[r.PostFormValue("token")]
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_token"})
		return
	}
	for _, m := range []map[string]grant{g.refresh, g.access} {
		for k, v := range m {
			if v.account == gr.account && v.client == gr.client {
				delete(m, k)
			}
		}
	}
	w.WriteHeader(http.StatusOK)
}

func (g *Google) serveDrive(w http.ResponseWriter, r *http.Request) {
	gr, ok := g.access[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
	if !ok {
		Refuse(w, http.StatusUnauthorized, "authError")
		return
	}
	p := r.URL.Path
	switch {
	case p == "/drive/v3/about":
		var used int
		for _, f := range g.Files {
			if f.owner == gr.account {
				used += len(f.Content)
			}
		}
		quota := map[string]string{"usage": strconv.Itoa(used)}
		if g.Limit > 0 {
			quota["limit"] = strconv.FormatInt(g.Limit, 10)
		}
		id := hex.EncodeToString([]byte(gr.account))
		writeJSON(w, http.StatusOK, map[string]any{"user": map[string]string{"permissionId": id, "emailAddress": gr.account}, "storageQuota": quota})
	case p == "/drive/v3/files/generateIds":
		n, _ := strconv.Atoi(r.URL.Query().Get("count"))
		ids := make([]string, n)
		for i := range ids {
			ids[i] = g.next("id")
		}
		writeJSON(w, http.StatusOK, map[string]any{"ids": ids})
	case p == "/drive/v3/files" && r.Method == http.MethodGet:
		g.list(w, r, gr)
	case p == "/drive/v3/files" && r.Method == http.MethodPost:
		if f, ok := g.newFile(w, r, gr); ok {
			g.Files[f.ID] = &f
			writeJSON(w, http.StatusOK, view(&f))
		}
	case p == "/upload/drive/v3/files" && r.Method == http.MethodPost:
		f, ok := g.newFile(w, r, gr)
		if !ok {
			return
		}
		total, _ := strconv.ParseInt(r.Header.Get("X-Upload-Content-Length"), 10, 64)
		id := g.next("session")
		g.sessions[id] = &session{meta: f, total: total}
		w.Header().Set("Location", g.URL+"/upload/drive/v3/files?upload_id="+id)
	case p == "/upload/drive/v3/files" && r.Method == http.MethodPut:
		g.uploadPart(w, r)
	case strings.HasPrefix(p, "/drive/v3/files/"):
		f := g.Files[strings.TrimPrefix(p, "/drive/v3/files/")]
		if f == nil || f.owner != gr.account || f.client != gr.client {
			Refuse(w, http.StatusNotFound, "notFound")
			return
		}
		switch {
		case r.Method == http.MethodPatch:
			var in struct {
				Trashed *bool `json:"trashed"`
			}
			_ = json.NewDecoder(r.Body).Decode(&in)
			if in.Trashed != nil {
				f.Trashed = *in.Trashed
			}
			writeJSON(w, http.StatusOK, view(f))
		case r.URL.Query().Get("alt") == "media":
			http.ServeContent(w, r, "", f.Created, bytes.NewReader(f.Content))
		default:
			writeJSON(w, http.StatusOK, view(f))
		}
	default:
		Refuse(w, http.StatusNotFound, "unknownMethod")
	}
}

func (g *Google) newFile(w http.ResponseWriter, r *http.Request, gr grant) (File, bool) {
	var in struct {
		ID, Name      string
		MimeType      string
		Parents       []string
		AppProperties map[string]string
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.ID == "" {
		Refuse(w, http.StatusBadRequest, "badRequest")
		return File{}, false
	}
	if g.Files[in.ID] != nil {
		Refuse(w, http.StatusConflict, "fileIdInUse")
		return File{}, false
	}
	for _, p := range in.Parents {
		if f := g.Files[p]; f == nil || f.owner != gr.account || f.client != gr.client {
			Refuse(w, http.StatusNotFound, "notFound")
			return File{}, false
		}
	}
	return File{ID: in.ID, Name: in.Name, Mime: in.MimeType, Parents: in.Parents, Props: in.AppProperties,
		Created: time.Now().Add(time.Duration(g.n) * time.Millisecond), owner: gr.account, client: gr.client}, true
}

var contentRange = regexp.MustCompile(`^bytes (?:\*|(\d+)-(\d+))/(\d+)$`)

func (g *Google) uploadPart(w http.ResponseWriter, r *http.Request) {
	s := g.sessions[r.URL.Query().Get("upload_id")]
	if s == nil {
		Refuse(w, http.StatusNotFound, "notFound")
		return
	}
	m := contentRange.FindStringSubmatch(r.Header.Get("Content-Range"))
	if m == nil || m[3] != strconv.FormatInt(s.total, 10) {
		Refuse(w, http.StatusBadRequest, "badRequest")
		return
	}
	if m[1] != "" {
		part, err := io.ReadAll(r.Body)
		from, _ := strconv.Atoi(m[1])
		to, _ := strconv.Atoi(m[2])
		if err != nil || from != len(s.data) || len(part) != to-from+1 || (int64(to)+1 < s.total && len(part)%(256<<10) != 0) {
			Refuse(w, http.StatusBadRequest, "badRequest")
			return
		}
		s.data = append(s.data, part...)
	}
	if int64(len(s.data)) < s.total {
		if len(s.data) > 0 {
			w.Header().Set("Range", fmt.Sprintf("bytes=0-%d", len(s.data)-1))
		}
		w.WriteHeader(http.StatusPermanentRedirect)
		return
	}
	f := s.meta
	f.Content = s.data
	g.Files[f.ID] = &f
	writeJSON(w, http.StatusOK, view(&f))
}

var (
	inParents = regexp.MustCompile(`^'([^']+)' in parents$`)
	hasProp   = regexp.MustCompile(`^appProperties has \{ key='([^']+)' and value='([^']+)' \}$`)
)

func (g *Google) list(w http.ResponseWriter, r *http.Request, gr grant) {
	var match []*File
	for _, f := range g.Files {
		if f.owner == gr.account && f.client == gr.client {
			match = append(match, f)
		}
	}
	// "and" also appears inside a property condition, so split on it only between conditions.
	q := strings.ReplaceAll(r.URL.Query().Get("q"), "' and value=", "'&value=")
	for _, cond := range strings.Split(q, " and ") {
		cond = strings.ReplaceAll(cond, "'&value=", "' and value=")
		var keep func(*File) bool
		if m := inParents.FindStringSubmatch(cond); m != nil {
			keep = func(f *File) bool { return len(f.Parents) == 1 && f.Parents[0] == m[1] }
		} else if m := hasProp.FindStringSubmatch(cond); m != nil {
			keep = func(f *File) bool { return f.Props[m[1]] == m[2] }
		} else if cond == "trashed = false" {
			keep = func(f *File) bool { return !f.Trashed }
		} else {
			Refuse(w, http.StatusBadRequest, "invalidQuery")
			return
		}
		var kept []*File
		for _, f := range match {
			if keep(f) {
				kept = append(kept, f)
			}
		}
		match = kept
	}
	sort.Slice(match, func(i, j int) bool { return match[i].Created.Before(match[j].Created) })
	// Small pages, so paging is always exercised.
	from, _ := strconv.Atoi(r.URL.Query().Get("pageToken"))
	to := min(from+2, len(match))
	out := map[string]any{}
	files := []any{}
	for _, f := range match[from:to] {
		files = append(files, view(f))
	}
	out["files"] = files
	if to < len(match) {
		out["nextPageToken"] = strconv.Itoa(to)
	}
	writeJSON(w, http.StatusOK, out)
}

func view(f *File) map[string]any {
	v := map[string]any{
		"id": f.ID, "name": f.Name, "mimeType": f.Mime, "createdTime": f.Created.UTC().Format(time.RFC3339Nano),
		"trashed": f.Trashed, "shared": f.Shared, "appProperties": f.Props, "capabilities": map[string]bool{"canAddChildren": true},
	}
	if f.Content != nil {
		sum := sha256.Sum256(f.Content)
		v["size"], v["sha256Checksum"] = strconv.Itoa(len(f.Content)), hex.EncodeToString(sum[:])
	}
	return v
}

// Refuse answers the way Drive reports an error.
func Refuse(w http.ResponseWriter, status int, reason string) {
	writeJSON(w, status, map[string]any{"error": map[string]any{"code": status, "message": reason, "errors": []any{map[string]string{"reason": reason}}}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Adopt stores f in folder as if the folder's owner had uploaded it. Call it under Lock.
func (g *Google) Adopt(f, folder *File) {
	f.Parents, f.owner, f.client = []string{folder.ID}, folder.owner, folder.client
	g.Files[f.ID] = f
}
