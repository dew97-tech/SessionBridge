package gdrive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// partSize is how much goes up per request. Google wants a multiple of 256 KiB.
var partSize int64 = 8 << 20

const (
	partLimit  = 10 * time.Minute // for one part, so a dead connection is noticed
	stallLimit = time.Minute      // without a single downloaded byte
)

// source is the content of an upload, known in full before it starts.
type source struct {
	r      io.ReaderAt
	size   int64
	sha256 string
}

var errSessionGone = errors.New("Google Drive forgot this upload")

// put uploads src as the new file f. The ID in f makes it safe to repeat: whatever fails on the way,
// there is never a second copy.
func (c *Client) put(ctx context.Context, f newFile, src source, onBytes func(int64)) error {
	for start := 1; ; start++ {
		done, err := c.putOnce(ctx, f, src, onBytes)
		if errors.Is(err, errSessionGone) && start < maxAttempts {
			continue
		}
		if errors.Is(err, errExists) { // an earlier attempt finished, but its answer got lost
			done, _, err = c.get(ctx, f.ID)
		}
		if err != nil {
			return err
		}
		return c.check(ctx, done, src)
	}
}

// check compares what Google stored with what was sent.
func (c *Client) check(ctx context.Context, stored *file, src source) error {
	if stored.SHA256 == "" {
		var err error
		if stored, _, err = c.get(ctx, stored.ID); err != nil {
			return err
		}
	}
	if stored.Size != src.size || (stored.SHA256 != "" && !strings.EqualFold(stored.SHA256, src.sha256)) {
		_ = c.trash(ctx, stored.ID)
		return errors.New("Google Drive stored something else than was uploaded: try again")
	}
	return nil
}

func (c *Client) putOnce(ctx context.Context, f newFile, src source, onBytes func(int64)) (*file, error) {
	session, err := c.startUpload(ctx, f, src.size)
	if err != nil {
		return nil, err
	}
	var offset int64
	ask := false // whether to ask first how much arrived
	for failures := 0; ; {
		n := min(partSize, src.size-offset)
		if ask {
			n = 0
		}
		done, next, retryAfter, err := c.putPart(ctx, session, src, offset, n)
		switch {
		case err == nil && done != nil:
			onBytes(src.size)
			return done, nil
		case err == nil:
			if next > offset {
				failures = 0
			} else if !ask {
				failures++
			}
			offset, ask = next, false
			onBytes(offset)
		case errors.Is(err, errNotFound):
			return nil, errSessionGone
		case !worthRetry(ctx, err):
			return nil, err
		default:
			failures++
			ask = true
		}
		if failures >= maxAttempts {
			if err == nil {
				err = errors.New("Google Drive accepts no more of this upload")
			}
			return nil, err
		}
		if failures > 0 {
			if err := pause(ctx, failures, retryAfter); err != nil {
				return nil, err
			}
		}
	}
}

func (c *Client) startUpload(ctx context.Context, f newFile, size int64) (string, error) {
	meta, err := json.Marshal(f)
	if err != nil {
		return "", err
	}
	header := http.Header{
		"Content-Type":            {"application/json; charset=utf-8"},
		"X-Upload-Content-Type":   {f.MimeType},
		"X-Upload-Content-Length": {strconv.FormatInt(size, 10)},
	}
	target := UploadURL + "/files?" + url.Values{"uploadType": {"resumable"}, "fields": {fileFields}}.Encode()
	attempt := func() (string, string, error) {
		ctx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		res, err := c.send(ctx, http.MethodPost, target, header, func() io.Reader { return strings.NewReader(string(meta)) })
		if err != nil {
			return "", "", err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return "", res.Header.Get("Retry-After"), readError(res)
		}
		loc := res.Header.Get("Location")
		if !sameHost(loc, UploadURL) { // it receives our access token
			return "", "", &apiError{Status: res.StatusCode, Message: "unexpected upload address"}
		}
		return loc, "", nil
	}
	for failures := 1; ; failures++ {
		session, retryAfter, err := attempt()
		if err == nil || !worthRetry(ctx, err) || failures == maxAttempts {
			return session, err
		}
		if err := pause(ctx, failures, retryAfter); err != nil {
			return "", err
		}
	}
}

func sameHost(a, b string) bool {
	ua, errA := url.Parse(a)
	ub, errB := url.Parse(b)
	return errA == nil && errB == nil && ua.Scheme == ub.Scheme && ua.Host == ub.Host && ua.Host != ""
}

// putPart sends n bytes from offset, or with n == 0 asks how far the upload got. It returns the
// finished file, or the offset Google wants next.
func (c *Client) putPart(ctx context.Context, session string, src source, offset, n int64) (done *file, next int64, retryAfter string, err error) {
	ctx, cancel := context.WithTimeout(ctx, partLimit)
	defer cancel()
	span := fmt.Sprintf("bytes */%d", src.size)
	if n > 0 {
		span = fmt.Sprintf("bytes %d-%d/%d", offset, offset+n-1, src.size)
	}
	res, err := c.send(ctx, http.MethodPut, session, http.Header{"Content-Range": {span}}, func() io.Reader {
		return io.NewSectionReader(src.r, offset, n)
	})
	if err != nil {
		return nil, 0, "", err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK, http.StatusCreated:
		var f file
		if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&f); err != nil {
			return nil, 0, "", fmt.Errorf("read Google Drive's answer: %w", err)
		}
		return &f, src.size, "", nil
	case http.StatusPermanentRedirect: // 308: more to send
		if r, ok := strings.CutPrefix(res.Header.Get("Range"), "bytes=0-"); ok {
			last, err := strconv.ParseInt(r, 10, 64)
			if err != nil || last < 0 || last >= src.size {
				return nil, 0, "", &apiError{Status: res.StatusCode, Message: "unexpected upload range"}
			}
			next = last + 1
		}
		return nil, next, "", nil
	case http.StatusGone:
		return nil, 0, "", errNotFound
	}
	return nil, 0, res.Header.Get("Retry-After"), readError(res)
}

// fetch downloads a file of a known size into dst, going on where a broken connection stopped.
func (c *Client) fetch(ctx context.Context, id string, size int64, dst *os.File, onBytes func(int64)) error {
	if err := validID(id); err != nil {
		return err
	}
	var offset int64
	for failures := 0; ; {
		n, retryAfter, err := c.fetchFrom(ctx, id, offset, size, dst, onBytes)
		if n > offset {
			failures = 0
		}
		offset = n
		if err == nil {
			return nil
		}
		failures++
		if !worthRetry(ctx, err) || failures == maxAttempts {
			return err
		}
		if err := pause(ctx, failures, retryAfter); err != nil {
			return err
		}
	}
}

func (c *Client) fetchFrom(ctx context.Context, id string, offset, size int64, dst *os.File, onBytes func(int64)) (at int64, retryAfter string, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	watchdog := time.AfterFunc(stallLimit, cancel)
	defer watchdog.Stop()

	header := http.Header{}
	if offset > 0 {
		header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	res, err := c.send(ctx, http.MethodGet, APIURL+"/files/"+id+"?alt=media", header, nil)
	if err != nil {
		return offset, "", err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		offset = 0
	case http.StatusPartialContent:
	default:
		return offset, res.Header.Get("Retry-After"), readError(res)
	}
	buf := make([]byte, 64<<10)
	for {
		n, rerr := res.Body.Read(buf)
		if n > 0 {
			watchdog.Reset(stallLimit)
			if offset+int64(n) > size {
				return offset, "", &apiError{Status: res.StatusCode, Message: "the file is larger than expected"}
			}
			if _, err := dst.WriteAt(buf[:n], offset); err != nil {
				return offset, "", &localError{err}
			}
			offset += int64(n)
			onBytes(offset)
		}
		if offset == size {
			return offset, "", nil
		}
		if rerr == io.EOF {
			rerr = io.ErrUnexpectedEOF
		}
		if rerr != nil {
			return offset, "", rerr
		}
	}
}

// localError is a problem on this computer, such as a full disk.
type localError struct{ error }

func (e *localError) Unwrap() error { return e.error }
