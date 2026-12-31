package gdrive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Google's addresses. Variables only so tests can point them at a fake.
var (
	APIURL    = "https://www.googleapis.com/drive/v3"
	UploadURL = "https://www.googleapis.com/upload/drive/v3"
)

const maxAttempts = 5

var (
	ErrFull          = errors.New("Google Drive is full")
	ErrFolderMissing = errors.New("the Google Drive backup folder was deleted or moved to the trash")
	errNotFound      = errors.New("not found in Google Drive")
	errExists        = errors.New("already in Google Drive")
)

// Tokens provides access tokens; *googleauth.Source implements it.
type Tokens interface {
	Token(ctx context.Context) (string, error)
	Drop(accessToken string)
}

// apiError is Google's answer to a request it refused.
type apiError struct {
	Status  int
	Reason  string
	Message string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("Google Drive answered %d %s: %s", e.Status, e.Reason, e.Message)
}

// Unwrap gives the answers callers act on a name.
func (e *apiError) Unwrap() error {
	switch {
	case e.Reason == "storageQuotaExceeded":
		return ErrFull
	case e.Status == http.StatusNotFound:
		return errNotFound
	case e.Status == http.StatusConflict:
		return errExists
	}
	return nil
}

func (e *apiError) temporary() bool {
	return e.Status == http.StatusTooManyRequests || e.Status >= 500 ||
		e.Status == http.StatusForbidden && (e.Reason == "rateLimitExceeded" || e.Reason == "userRateLimitExceeded")
}

func readError(res *http.Response) *apiError {
	var body struct {
		Error struct {
			Message string `json:"message"`
			Errors  []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body)
	e := &apiError{Status: res.StatusCode, Message: body.Error.Message}
	if len(body.Error.Errors) > 0 {
		e.Reason = body.Error.Errors[0].Reason
	}
	return e
}

// sleep waits between attempts; a variable so tests do not.
var sleep = func(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// pause waits longer after each failure, with some randomness so computers do not retry in step.
func pause(ctx context.Context, failures int, retryAfter string) error {
	d := time.Second<<min(failures-1, 5) + rand.N(time.Second)
	if s, err := strconv.Atoi(retryAfter); err == nil && s > 0 {
		d = max(d, min(time.Duration(s)*time.Second, 2*time.Minute))
	}
	return sleep(ctx, d)
}

// send makes one request with a current access token. A token Google refuses is replaced once.
// The caller closes the body.
func (c *Client) send(ctx context.Context, method, target string, header http.Header, body func() io.Reader) (*http.Response, error) {
	for try := 0; ; try++ {
		tok, err := c.tokens.Token(ctx)
		if err != nil {
			var unreachable *url.Error
			if errors.As(err, &unreachable) {
				return nil, err
			}
			return nil, &authError{err}
		}
		var rd io.Reader
		if body != nil {
			rd = body()
		}
		req, err := http.NewRequestWithContext(ctx, method, target, rd)
		if err != nil {
			return nil, err
		}
		if header != nil {
			req.Header = header.Clone()
		}
		if s, ok := rd.(*io.SectionReader); ok { // net/http does not know its length
			req.ContentLength = s.Size()
			if s.Size() == 0 {
				req.Body = http.NoBody
			}
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		res, err := c.http.Do(req)
		if err != nil {
			// net/http puts the address into the error, and an upload address works like a password.
			var ue *url.Error
			if errors.As(err, &ue) {
				err = ue.Err
			}
			return nil, fmt.Errorf("reach Google Drive at %s: %w", req.URL.Host, err)
		}
		if res.StatusCode == http.StatusUnauthorized && try == 0 {
			_ = res.Body.Close()
			c.tokens.Drop(tok)
			continue
		}
		return res, nil
	}
}

// authError marks a failure to get a token, which trying again does not fix here.
type authError struct{ error }

func (e *authError) Unwrap() error { return e.error }

// call makes a small JSON request and decodes the answer into out. It retries what may pass, so
// creating something needs an ID chosen beforehand: then a repeat cannot create it twice.
func (c *Client) call(ctx context.Context, method, path string, query url.Values, in, out any) (http.Header, error) {
	var payload []byte
	header := http.Header{}
	if in != nil {
		var err error
		if payload, err = json.Marshal(in); err != nil {
			return nil, err
		}
		header.Set("Content-Type", "application/json; charset=utf-8")
	}
	target := APIURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	attempt := func() (http.Header, string, error) {
		ctx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		var body func() io.Reader
		if payload != nil {
			body = func() io.Reader { return bytes.NewReader(payload) }
		}
		res, err := c.send(ctx, method, target, header, body)
		if err != nil {
			return nil, "", err
		}
		defer res.Body.Close()
		if res.StatusCode/100 != 2 {
			return nil, res.Header.Get("Retry-After"), readError(res)
		}
		if out != nil {
			if err := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(out); err != nil {
				return nil, "", fmt.Errorf("read Google Drive's answer: %w", err)
			}
		}
		return res.Header, "", nil
	}
	for failures := 1; ; failures++ {
		h, retryAfter, err := attempt()
		if err == nil || !worthRetry(ctx, err) || failures == maxAttempts {
			return h, err
		}
		if err := pause(ctx, failures, retryAfter); err != nil {
			return nil, err
		}
	}
}

// worthRetry reports whether the same request may work later: not when Google said a clear no, the
// sign-in is gone, this computer has the problem, or the whole operation was stopped.
func worthRetry(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	var ae *apiError
	if errors.As(err, &ae) {
		return ae.temporary()
	}
	var au *authError
	var lo *localError
	return !errors.As(err, &au) && !errors.As(err, &lo)
}

// file is the part of Google's file record this package uses.
type file struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	MimeType   string            `json:"mimeType"`
	Size       int64             `json:"size,string"`
	Created    time.Time         `json:"createdTime"`
	SHA256     string            `json:"sha256Checksum"`
	Trashed    bool              `json:"trashed"`
	Shared     bool              `json:"shared"`
	Properties map[string]string `json:"appProperties"`
	Can        struct {
		AddChildren bool `json:"canAddChildren"`
	} `json:"capabilities"`
}

const fileFields = "id,name,mimeType,size,createdTime,sha256Checksum,trashed,shared,appProperties,capabilities(canAddChildren)"

// newFile is what this package tells Google when it creates something.
type newFile struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	MimeType   string            `json:"mimeType"`
	Parents    []string          `json:"parents,omitempty"`
	Properties map[string]string `json:"appProperties"`
}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// validID guards the places where an ID becomes part of an address, a query or a file name.
func validID(id string) error {
	if !idPattern.MatchString(id) {
		return fmt.Errorf("invalid Google Drive id %q", id)
	}
	return nil
}

func (c *Client) get(ctx context.Context, id string) (*file, http.Header, error) {
	if err := validID(id); err != nil {
		return nil, nil, err
	}
	var f file
	h, err := c.call(ctx, http.MethodGet, "/files/"+id, url.Values{"fields": {fileFields}}, nil, &f)
	return &f, h, err
}

// find returns the files that match every condition and are not in the trash, oldest first.
func (c *Client) find(ctx context.Context, conditions ...string) ([]file, error) {
	q := url.Values{
		"q":        {strings.Join(append(conditions, "trashed = false"), " and ")},
		"fields":   {"nextPageToken,files(" + fileFields + ")"},
		"pageSize": {"1000"},
	}
	var out []file
	for {
		var page struct {
			Next  string `json:"nextPageToken"`
			Files []file `json:"files"`
		}
		if _, err := c.call(ctx, http.MethodGet, "/files", q, nil, &page); err != nil {
			return nil, err
		}
		for _, f := range page.Files {
			if validID(f.ID) == nil {
				out = append(out, f)
			}
		}
		if page.Next == "" {
			// Sorted here: Google advises against asking for this order on large collections.
			sort.SliceStable(out, func(i, j int) bool { return out[i].Created.Before(out[j].Created) })
			return out, nil
		}
		q.Set("pageToken", page.Next)
	}
}

func ofKind(kind string) string {
	return fmt.Sprintf("appProperties has { key='%s' and value='%s' }", propKind, kind)
}

func (c *Client) newIDs(ctx context.Context, n int) ([]string, error) {
	var out struct {
		IDs []string `json:"ids"`
	}
	_, err := c.call(ctx, http.MethodGet, "/files/generateIds", url.Values{"count": {strconv.Itoa(n)}, "space": {"drive"}, "type": {"files"}}, nil, &out)
	if err != nil {
		return nil, err
	}
	if len(out.IDs) != n {
		return nil, fmt.Errorf("Google Drive offered %d ids instead of %d", len(out.IDs), n)
	}
	return out.IDs, nil
}

// trash moves files to the user's Drive trash, where they can still be recovered.
func (c *Client) trash(ctx context.Context, ids ...string) error {
	for _, id := range ids {
		if err := validID(id); err != nil {
			return err
		}
		_, err := c.call(ctx, http.MethodPatch, "/files/"+id, url.Values{"fields": {"id"}}, map[string]bool{"trashed": true}, nil)
		if err != nil && !errors.Is(err, errNotFound) {
			return err
		}
	}
	return nil
}
