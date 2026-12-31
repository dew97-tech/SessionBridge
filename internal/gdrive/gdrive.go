// Package gdrive keeps backups in the user's own Google Drive. Everything is encrypted before it
// leaves this computer, and the drive.file scope hides all other files in the Drive from the app.
//
// A backup is two files in a folder: the encrypted archive, and an encrypted index that names the
// archive's exact content. The index goes up last, so an archive without one is unfinished.
package gdrive

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/remote"
)

// Files carry these private properties, so the user may rename and move them freely. They are
// readable by Google and must not say anything about the chats.
const (
	propKind   = "sb_kind"
	propSet    = "sb_set" // ties an archive to its index
	propFormat = "sb_format"

	kindRoot    = "root"
	kindFolder  = "folder"
	kindArchive = "archive"
	kindIndex   = "index"
	kindPathMap = "pathmap"
)

const (
	rootName      = "SessionBridge"
	folderMime    = "application/vnd.google-apps.folder"
	binaryMime    = "application/octet-stream"
	indexExt      = ".index.enc"
	pathMapName   = "pathmap.enc"
	formatVersion = 1
	maxSmallFile  = 64 << 20 // an index lists every file of a backup

	// unfinishedAfter leaves other computers time to finish an upload before its remains are cleared.
	unfinishedAfter = 24 * time.Hour
)

// Options says where a Client keeps backups and how.
type Options struct {
	FolderID   string
	FolderName string
	Passphrase string
	KeepLast   int
	CacheDir   string // keeps decrypted indexes between calls
}

// Client talks to one Google Drive. With a folder it is a remote.Store.
type Client struct {
	tokens Tokens
	http   *http.Client
	opt    Options
}

var _ remote.Store = (*Client)(nil)

// New returns a client that signs its requests with tokens.
func New(tokens Tokens, opt Options) *Client {
	return &Client{tokens: tokens, http: httpClient, opt: opt}
}

var httpClient = func() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = 2 * time.Minute
	return &http.Client{Transport: t}
}()

// Account is the signed-in Google user and their storage.
type Account struct {
	ID    string
	Email string
	Used  int64
	Limit int64 // 0 when unlimited
}

// Account asks who is signed in.
func (c *Client) Account(ctx context.Context) (*Account, error) {
	var out struct {
		User struct {
			ID    string `json:"permissionId"`
			Email string `json:"emailAddress"`
		} `json:"user"`
		Quota struct {
			Limit int64 `json:"limit,string"`
			Usage int64 `json:"usage,string"`
		} `json:"storageQuota"`
	}
	if _, err := c.call(ctx, http.MethodGet, "/about", url.Values{"fields": {"user(permissionId,emailAddress),storageQuota(limit,usage)"}}, nil, &out); err != nil {
		return nil, err
	}
	if out.User.ID == "" {
		return nil, errors.New("Google Drive did not say which account is signed in")
	}
	if out.User.Email == "" { // the user may hide it
		out.User.Email = "your Google account"
	}
	return &Account{ID: out.User.ID, Email: out.User.Email, Used: out.Quota.Usage, Limit: out.Quota.Limit}, nil
}

// Folder is one backup folder in the user's Drive.
type Folder struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Shared bool   `json:"shared"` // other people can open it
}

// Folders lists the backup folders this app created, by name.
func (c *Client) Folders(ctx context.Context) ([]Folder, error) {
	files, err := c.find(ctx, ofKind(kindFolder))
	if err != nil {
		return nil, err
	}
	out := make([]Folder, 0, len(files))
	for _, f := range files {
		out = append(out, Folder{ID: f.ID, Name: f.Name, Shared: f.Shared})
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

// OpenFolder looks up a backup folder and fails with ErrFolderMissing when it is gone.
func (c *Client) OpenFolder(ctx context.Context, id string) (*Folder, error) {
	f, _, err := c.openFolder(ctx, id)
	if err != nil {
		return nil, err
	}
	return &Folder{ID: f.ID, Name: f.Name, Shared: f.Shared}, nil
}

func (c *Client) openFolder(ctx context.Context, id string) (*file, http.Header, error) {
	f, h, err := c.get(ctx, id)
	if errors.Is(err, errNotFound) || err == nil && f.Trashed {
		return nil, nil, ErrFolderMissing
	}
	if err != nil {
		return nil, nil, err
	}
	if f.MimeType != folderMime || f.Properties[propKind] != kindFolder {
		return nil, nil, errors.New("that is not a SessionBridge backup folder")
	}
	return f, h, nil
}

// CreateFolder makes a backup folder inside the app's own top folder.
func (c *Client) CreateFolder(ctx context.Context, name string) (*Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 || strings.ContainsFunc(name, unicode.IsControl) {
		return nil, errors.New("a folder name needs 1 to 100 characters")
	}
	existing, err := c.Folders(ctx)
	if err != nil {
		return nil, err
	}
	for _, f := range existing {
		if strings.EqualFold(f.Name, name) {
			return nil, fmt.Errorf("there is already a folder called %q", f.Name)
		}
	}
	// Two computers may both have made a top folder; everyone uses the older one.
	roots, err := c.find(ctx, ofKind(kindRoot))
	if err != nil {
		return nil, err
	}
	var root string
	if len(roots) > 0 {
		root = roots[0].ID
	} else if root, err = c.makeFolder(ctx, rootName, kindRoot, ""); err != nil {
		return nil, err
	}
	id, err := c.makeFolder(ctx, name, kindFolder, root)
	if err != nil {
		return nil, err
	}
	return c.OpenFolder(ctx, id)
}

func (c *Client) makeFolder(ctx context.Context, name, kind, parent string) (string, error) {
	ids, err := c.newIDs(ctx, 1)
	if err != nil {
		return "", err
	}
	f := newFile{ID: ids[0], Name: name, MimeType: folderMime, Properties: props(kind, "")}
	if parent != "" {
		f.Parents = []string{parent}
	}
	_, err = c.call(ctx, http.MethodPost, "/files", url.Values{"fields": {"id"}}, f, nil)
	if err != nil && !errors.Is(err, errExists) { // it exists when only the answer got lost
		return "", err
	}
	return f.ID, nil
}

func props(kind, set string) map[string]string {
	p := map[string]string{propKind: kind, propFormat: fmt.Sprint(formatVersion)}
	if set != "" {
		p[propSet] = set
	}
	return p
}

// TestConnection checks that the backup folder is there and can be written.
func (c *Client) TestConnection(ctx context.Context) (*remote.TestResult, error) {
	start := time.Now()
	f, h, err := c.openFolder(ctx, c.opt.FolderID)
	if err != nil {
		return nil, err
	}
	res := &remote.TestResult{Host: "Google Drive", RemoteDir: f.Name, Writable: f.Can.AddChildren, LatencyMs: time.Since(start).Milliseconds()}
	if at, err := http.ParseTime(h.Get("Date")); err == nil {
		res.ClockAhead = int64(time.Since(at).Round(time.Second) / time.Second)
	}
	return res, nil
}

// index describes one stored archive. It is encrypted, and its hash pins the archive next to it: an
// archive that was swapped or changed in Drive is noticed before it is opened.
type index struct {
	Format   int               `json:"format"`
	Name     string            `json:"name"` // the archive's name on the computer that made it
	Size     int64             `json:"size"`
	SHA256   string            `json:"sha256"`
	Manifest *archive.Manifest `json:"manifest"`
}

// backup is an archive in the folder. index is nil when it is unfinished or cannot be read.
type backup struct {
	archive   file
	indexFile *file
	index     *index
	locked    bool
}

func (c *Client) inFolder(kind string) []string {
	return []string{fmt.Sprintf("'%s' in parents", c.opt.FolderID), ofKind(kind)}
}

// backups reads the folder, newest first.
func (c *Client) backups(ctx context.Context, cacheDir string) ([]backup, error) {
	if err := validID(c.opt.FolderID); err != nil {
		return nil, err
	}
	archives, err := c.find(ctx, c.inFolder(kindArchive)...)
	if err != nil {
		return nil, err
	}
	indexes, err := c.find(ctx, c.inFolder(kindIndex)...)
	if err != nil {
		return nil, err
	}
	bySet := map[string]*file{}
	for i := range indexes {
		bySet[indexes[i].Properties[propSet]] = &indexes[i]
	}
	out := make([]backup, len(archives))
	errs := make([]error, len(archives))
	slots := make(chan struct{}, 4) // opening an index takes 64 MiB of memory for a moment
	var wg sync.WaitGroup
	for i, a := range archives {
		out[i] = backup{archive: a, indexFile: bySet[a.Properties[propSet]]}
		if out[i].indexFile == nil {
			continue
		}
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			out[i].index, out[i].locked, errs[i] = c.readIndex(ctx, out[i].indexFile, cacheDir)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].time().After(out[j].time()) })
	return out, nil
}

func (b backup) time() time.Time {
	if b.index != nil {
		return b.index.Manifest.CreatedUTC
	}
	return b.archive.Created
}

func (c *Client) readIndex(ctx context.Context, f *file, cacheDir string) (ix *index, locked bool, err error) {
	cached := ""
	if cacheDir != "" && len(f.SHA256) == 64 && validID(f.SHA256) == nil {
		cached = filepath.Join(cacheDir, "gdrive-"+f.SHA256+".json")
		if b, err := os.ReadFile(cached); err == nil {
			if ix := parseIndex(b); ix != nil {
				return ix, false, nil
			}
		}
	}
	data, err := c.readSmall(ctx, f)
	if errors.Is(err, errNotFound) { // removed by another computer just now
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	plain, err := remote.DecryptBytes(data, c.opt.Passphrase)
	if err != nil {
		return nil, true, nil
	}
	if ix = parseIndex(plain); ix != nil && cached != "" {
		_ = os.MkdirAll(cacheDir, 0o700)
		_ = os.WriteFile(cached, plain, 0o600)
	}
	return ix, false, nil
}

// parseIndex returns nil for anything this version cannot use safely.
func parseIndex(b []byte) *index {
	var ix index
	if json.Unmarshal(b, &ix) != nil || ix.Format != formatVersion || ix.Manifest == nil ||
		remote.ValidateName(ix.Name) != nil || !strings.HasSuffix(ix.Name, archive.Ext) {
		return nil
	}
	return &ix
}

// readSmall downloads a file that fits in memory.
func (c *Client) readSmall(ctx context.Context, f *file) ([]byte, error) {
	if f.Size > maxSmallFile {
		return nil, fmt.Errorf("%s in Google Drive is too large", f.Name)
	}
	tmp, err := os.CreateTemp("", "sessionbridge-drive-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if err := c.fetch(ctx, f.ID, f.Size, tmp, func(int64) {}); err != nil {
		return nil, err
	}
	return io.ReadAll(io.NewSectionReader(tmp, 0, f.Size))
}

// named gives every finished backup the name it had on its computer. When two share one, the older
// keeps its name in Drive.
func named(all []backup) map[string]backup {
	out := make(map[string]backup, len(all))
	for _, b := range all {
		if b.indexFile == nil {
			continue
		}
		name := b.archive.Name
		if b.index != nil {
			if _, taken := out[b.index.Name+remote.EncryptedExt]; !taken {
				name = b.index.Name + remote.EncryptedExt
			}
		}
		out[name] = b
	}
	return out
}

// List returns the finished backups in the folder, newest first.
func (c *Client) List(ctx context.Context, cacheDir string) ([]remote.RemoteArchive, error) {
	all, err := c.backups(ctx, cacheDir)
	if err != nil {
		return nil, err
	}
	var out []remote.RemoteArchive
	for name, b := range named(all) {
		ra := remote.RemoteArchive{
			Name: name, Remote: c.where(name), Size: b.archive.Size, ModTime: b.archive.Created.UTC(),
			Encrypted: true, Locked: b.locked,
		}
		if b.index != nil {
			ra.Manifest = b.index.Manifest
		}
		out = append(out, ra)
	}
	when := func(r remote.RemoteArchive) time.Time {
		if r.Manifest != nil {
			return r.Manifest.CreatedUTC
		}
		return r.ModTime
	}
	sort.Slice(out, func(i, j int) bool {
		if ti, tj := when(out[i]), when(out[j]); !ti.Equal(tj) {
			return ti.After(tj)
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func (c *Client) where(name string) string { return c.opt.FolderName + "/" + name }

func (c *Client) lookup(ctx context.Context, name, cacheDir string) (*backup, error) {
	if err := remote.ValidateName(name); err != nil {
		return nil, err
	}
	all, err := c.backups(ctx, cacheDir)
	if err != nil {
		return nil, err
	}
	b, ok := named(all)[name]
	if !ok {
		return nil, fmt.Errorf("%s is not in the Google Drive folder %s", name, c.opt.FolderName)
	}
	return &b, nil
}

// Upload encrypts a local archive and stores it with its index.
func (c *Client) Upload(ctx context.Context, localArchivePath string, prog progress.Func) (string, error) {
	name := filepath.Base(localArchivePath)
	m, err := archive.ReadManifest(localArchivePath)
	if err != nil {
		return "", err
	}
	if _, _, err := c.openFolder(ctx, c.opt.FolderID); err != nil {
		return "", err
	}

	tmp, err := os.CreateTemp("", "sessionbridge-enc-*")
	if err != nil {
		return "", err
	}
	encrypted := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(encrypted)
	progress.Emit(prog, progress.Event{Stage: "Encrypting", Label: name})
	if err := remote.EncryptFile(localArchivePath, encrypted, c.opt.Passphrase); err != nil {
		return "", err
	}
	f, err := os.Open(encrypted)
	if err != nil {
		return "", err
	}
	defer f.Close()
	size, sum, err := archive.HashFile(encrypted)
	if err != nil {
		return "", err
	}
	content := source{r: f, size: size, sha256: sum}

	acc, err := c.Account(ctx)
	if err != nil {
		return "", err
	}
	if free := acc.Limit - acc.Used; acc.Limit > 0 && size > free {
		return "", fmt.Errorf("%w: this backup needs %.1f MB, %.1f MB are free", ErrFull, float64(size)/1e6, float64(max(free, 0))/1e6)
	}

	ix, err := json.Marshal(index{Format: formatVersion, Name: name, Size: size, SHA256: sum, Manifest: m})
	if err != nil {
		return "", err
	}
	if ix, err = remote.EncryptBytes(ix, c.opt.Passphrase); err != nil {
		return "", err
	}
	if len(ix) > maxSmallFile { // no computer could list it
		return "", errors.New("this backup has too many files for Google Drive: back up fewer apps or chats at once")
	}
	ids, err := c.newIDs(ctx, 2)
	if err != nil {
		return "", err
	}
	var r [4]byte
	_, _ = rand.Read(r[:])
	set := hex.EncodeToString(r[:])
	stem := m.CreatedUTC.UTC().Format("2006-01-02_15-04") + "_" + set
	upload := func() error {
		err := c.put(ctx, c.newFile(ids[0], stem+archive.Ext+remote.EncryptedExt, kindArchive, set), content, func(done int64) {
			progress.Emit(prog, progress.Event{Stage: "Uploading", BytesDone: done, BytesTotal: size, Label: name})
		})
		if err != nil {
			return err
		}
		return c.put(ctx, c.newFile(ids[1], stem+indexExt, kindIndex, set), inMemory(ix), func(int64) {})
	}
	if err := upload(); err != nil {
		// Best effort, also when the user stopped it; otherwise a later upload clears the remains.
		tidy, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		_ = c.trash(tidy, ids...)
		return "", err
	}
	c.tidy(ctx, set, name, m)
	return c.where(name + remote.EncryptedExt), nil
}

func (c *Client) newFile(id, name, kind, set string) newFile {
	return newFile{ID: id, Name: name, MimeType: binaryMime, Parents: []string{c.opt.FolderID}, Properties: props(kind, set)}
}

func inMemory(b []byte) source {
	sum := sha256.Sum256(b)
	return source{r: strings.NewReader(string(b)), size: int64(len(b)), sha256: hex.EncodeToString(sum[:])}
}

// tidy runs after an upload: it retires the previous version of the same archive, what is left of
// uploads that never finished, and old backups beyond KeepLast. The new backup is safe already, so
// problems here wait for the next time.
func (c *Client) tidy(ctx context.Context, set, name string, m *archive.Manifest) {
	all, err := c.backups(ctx, c.opt.CacheDir)
	if err != nil {
		return
	}
	var keep []remote.RetainItem
	bySet := map[string]backup{}
	for _, b := range all {
		s := b.archive.Properties[propSet]
		replaced := s != set && b.index != nil && b.index.Name == name && isNewerVersion(m, b.index.Manifest)
		unfinished := b.indexFile == nil && time.Since(b.archive.Created) > unfinishedAfter
		if replaced || unfinished {
			_ = c.remove(ctx, b)
			continue
		}
		it := remote.RetainItem{Name: s, Time: b.time()}
		if b.index != nil {
			it.Manifest = b.index.Manifest
		}
		keep = append(keep, it)
		bySet[s] = b
	}
	for _, s := range remote.Prunable(keep, c.opt.KeepLast) {
		_ = c.remove(ctx, bySet[s])
	}
}

// isNewerVersion reports whether m is old uploaded again, possibly with chats cleaned out of it. The
// name does not tell: two computers called the same may make different backups in the same minute.
func isNewerVersion(m, old *archive.Manifest) bool {
	if m.Host != old.Host || m.OS != old.OS || !m.CreatedUTC.Equal(old.CreatedUTC) {
		return false
	}
	had := make(map[string]string, len(old.Files))
	for _, f := range old.Files {
		had[f.Path] = f.SHA256
	}
	for _, f := range m.Files {
		if had[f.Path] != f.SHA256 {
			return false
		}
	}
	return true
}

// remove takes the index first, so a half-removed backup counts as unfinished.
func (c *Client) remove(ctx context.Context, b backup) error {
	var ids []string
	if b.indexFile != nil {
		ids = append(ids, b.indexFile.ID)
	}
	return c.trash(ctx, append(ids, b.archive.ID)...)
}

// Download fetches a backup, checks it against its index, and opens it into cacheDir.
func (c *Client) Download(ctx context.Context, name, cacheDir string, prog progress.Func) (string, error) {
	if cacheDir == "" {
		cacheDir = os.TempDir()
	}
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return "", err
	}
	b, err := c.lookup(ctx, name, cacheDir)
	if err != nil {
		return "", err
	}
	if b.locked {
		return "", errors.New("decryption failed: wrong passphrase or corrupted archive")
	}
	if b.index == nil {
		return "", errors.New("this backup was made by a newer SessionBridge: update this computer first")
	}
	partial := filepath.Join(cacheDir, name+".partial")
	out, err := os.OpenFile(partial, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	err = c.fetch(ctx, b.archive.ID, b.index.Size, out, func(done int64) {
		progress.Emit(prog, progress.Event{Stage: "Downloading", BytesDone: done, BytesTotal: b.index.Size, Label: name})
	})
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		var sum string
		if _, sum, err = archive.HashFile(partial); err == nil && sum != b.index.SHA256 {
			err = errors.New("checksum mismatch: the backup in Google Drive is not the one that was uploaded")
		}
	}
	if err != nil {
		_ = os.Remove(partial)
		return "", err
	}
	return remote.FinishDownload(partial, cacheDir, name, c.opt.Passphrase, prog)
}

// Delete moves a backup to the Drive trash.
func (c *Client) Delete(ctx context.Context, name string) error {
	b, err := c.lookup(ctx, name, c.opt.CacheDir)
	if err != nil {
		return err
	}
	return c.remove(ctx, *b)
}

// pathMaps returns the stored folder pairs, normally one file. Two computers may have written at once.
func (c *Client) pathMaps(ctx context.Context) ([]file, error) {
	if err := validID(c.opt.FolderID); err != nil {
		return nil, err
	}
	return c.find(ctx, c.inFolder(kindPathMap)...)
}

// ReadPathMap returns the folder pairs shared between the user's computers.
func (c *Client) ReadPathMap(ctx context.Context) (pathmap.Map, bool, error) {
	files, err := c.pathMaps(ctx)
	if err != nil || len(files) == 0 {
		return nil, false, err
	}
	data, err := c.readSmall(ctx, &files[len(files)-1])
	if err != nil {
		return nil, false, err
	}
	if data, err = remote.DecryptBytes(data, c.opt.Passphrase); err != nil {
		return nil, false, err
	}
	m := pathmap.Map{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, false, fmt.Errorf("read the shared folder pairs: %w", err)
	}
	return m, len(files) > 1, nil
}

// WritePathMap replaces the shared folder pairs.
func (c *Client) WritePathMap(ctx context.Context, m pathmap.Map) error {
	if m == nil {
		m = pathmap.Map{}
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if data, err = remote.EncryptBytes(data, c.opt.Passphrase); err != nil {
		return err
	}
	old, err := c.pathMaps(ctx)
	if err != nil {
		return err
	}
	ids, err := c.newIDs(ctx, 1)
	if err != nil {
		return err
	}
	if err := c.put(ctx, c.newFile(ids[0], pathMapName, kindPathMap, ""), inMemory(data), func(int64) {}); err != nil {
		return err
	}
	for _, f := range old {
		if err := c.trash(ctx, f.ID); err != nil {
			return err
		}
	}
	return nil
}
