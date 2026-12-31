// Package archive writes and reads sessionbridge backups: a zstd-compressed tar whose first entry
// is manifest.json, followed by the files it lists. A copy of the manifest is written next to
// the archive (<name>.manifest.json) so listing does not need to decompress anything.
package archive

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"

	"sessionbridge/internal/progress"
	"sessionbridge/internal/sqlitesnap"
)

// Format identifies the archive layout version.
const Format = "chatvault/1" // the project's old name; kept so existing archives stay readable

// Ext is the archive file extension.
const Ext = ".tar.zst"

// Manifest describes one backup.
type Manifest struct {
	Format      string         `json:"format"`
	ToolVersion string         `json:"tool_version"`
	CreatedUTC  time.Time      `json:"created_utc"`
	Host        string         `json:"host"`
	OS          string         `json:"os"`
	Arch        string         `json:"arch"`
	Partial     bool           `json:"partial"` // only selected sessions, not whole profiles
	Note        string         `json:"note,omitempty"` // the user's name for this backup, or "pre-restore"; optional, so the format stays chatvault/1
	Profiles    []ProfileEntry `json:"profiles"`
	Sessions    []SessionEntry `json:"sessions,omitempty"`
	Files       []FileEntry    `json:"files"`
}

// SessionEntry indexes one conversation inside the archive.
type SessionEntry struct {
	Key         string         `json:"key"`
	Profile     string         `json:"profile"`
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Project     string         `json:"project"`
	ProjectPath string         `json:"project_path,omitempty"`
	Format      string         `json:"format"`
	Updated     time.Time      `json:"updated"`
	Size        int64          `json:"size"`
	Files       []string       `json:"files"` // archive paths
	SummaryRow  sqlitesnap.Row `json:"summary_row,omitempty"`
}

// HasChat reports whether the conversation itself is in the archive. Older versions could list a
// chat they had failed to read; such an entry must never count as a backup of it.
func (s SessionEntry) HasChat() bool {
	for _, f := range s.Files {
		switch s.Format {
		case "jsonl":
			if path.Base(f) == s.ID+".jsonl" {
				return true
			}
		case "db", "pb":
			if strings.HasSuffix(f, "/conversations/"+s.ID+"."+s.Format) {
				return true
			}
		default:
			return true
		}
	}
	return false
}

// ProfileEntry records per-app context at backup time.
type ProfileEntry struct {
	Name         string         `json:"name"`
	Roots        []RootEntry    `json:"roots"`
	AppVersion   string         `json:"app_version,omitempty"`
	AppRunning   bool           `json:"app_running"`
	RunningProcs []string       `json:"running_procs,omitempty"`
	Optional     bool           `json:"optional_included"`
	Counts       map[string]int `json:"counts"`
	Redacted     []string       `json:"redacted,omitempty"`
	Skipped      []Skipped      `json:"skipped,omitempty"`
}

// RootEntry maps a root ID to the absolute source path.
type RootEntry struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

// Skipped records files that were deliberately or unavoidably left out.
type Skipped struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// File kinds.
const (
	KindFile         = "file"
	KindSQLite       = "sqlite"
	KindJSONRedacted = "json-redacted"
)

// FileEntry is one archived file. Path is "<profile>/<rootID>/<rel>" (slash-separated).
type FileEntry struct {
	Path    string           `json:"path"`
	Size    int64            `json:"size"`
	SHA256  string           `json:"sha256"`
	Kind    string           `json:"kind"`
	ModTime time.Time        `json:"mtime"`
	SQLite  *sqlitesnap.Info `json:"sqlite,omitempty"`
	Lines   int              `json:"-"` // transcript length, filled in while planning a restore
}

// Split returns profile, rootID, rel for an archive path.
func (f FileEntry) Split() (profile, root, rel string) {
	parts := strings.SplitN(f.Path, "/", 3)
	if len(parts) != 3 {
		return "", "", ""
	}
	return parts[0], parts[1], parts[2]
}

// SafeRel rejects absolute or escaping archive paths (zip-slip).
func SafeRel(p string) error {
	if p == "" || strings.Contains(p, `\`) || path.IsAbs(p) || filepath.IsAbs(p) || strings.Contains(p, ":") {
		return fmt.Errorf("unsafe archive path %q", p)
	}
	if c := path.Clean(p); c != p || c == ".." || strings.HasPrefix(c, "../") {
		return fmt.Errorf("unsafe archive path %q", p)
	}
	return nil
}

// SidecarPath is where the manifest copy for an archive lives.
func SidecarPath(archivePath string) string {
	return strings.TrimSuffix(archivePath, Ext) + ".manifest.json"
}

// HashFile returns size and hex sha256.
func HashFile(p string) (int64, string, error) {
	f, err := os.Open(p)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return n, hex.EncodeToString(h.Sum(nil)), err
}

// Write packs stageDir (laid out as the manifest's Paths) into outPath atomically.
func Write(outPath, stageDir string, m *Manifest) error {
	return WriteWithProgress(outPath, stageDir, m, nil)
}

// WriteWithProgress packs stageDir into outPath atomically while reporting progress.
func WriteWithProgress(outPath, stageDir string, m *Manifest, prog progress.Func) error {
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Path < m.Files[j].Path })
	mj, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o700); err != nil {
		return err
	}
	partial := outPath + ".partial"
	f, err := os.OpenFile(partial, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			f.Close()
			os.Remove(partial)
		}
	}()
	zw, err := zstd.NewWriter(f, zstd.WithEncoderLevel(zstd.SpeedDefault))
	if err != nil {
		return err
	}
	tw := tar.NewWriter(zw)
	if err := tw.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0o644, Size: int64(len(mj)), ModTime: m.CreatedUTC, Format: tar.FormatPAX}); err != nil {
		return err
	}
	if _, err := tw.Write(mj); err != nil {
		return err
	}
	var totalBytes int64
	for _, fe := range m.Files {
		totalBytes += fe.Size
	}
	var doneBytes int64
	for i, fe := range m.Files {
		progress.Emit(prog, progress.Event{
			Stage:      "Packing",
			Index:      i + 1,
			Total:      len(m.Files),
			BytesDone:  doneBytes,
			BytesTotal: totalBytes,
			Label:      fe.Path,
		})
		if err := addFile(tw, filepath.Join(stageDir, filepath.FromSlash(fe.Path)), fe); err != nil {
			return err
		}
		doneBytes += fe.Size
	}
	progress.Emit(prog, progress.Event{
		Stage:      "Packing",
		Index:      len(m.Files),
		Total:      len(m.Files),
		BytesDone:  totalBytes,
		BytesTotal: totalBytes,
		Label:      filepath.Base(outPath),
	})
	if err := tw.Close(); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(partial, outPath); err != nil {
		return err
	}
	ok = true
	_ = os.Chmod(outPath, 0o600)
	if err := os.WriteFile(SidecarPath(outPath), mj, 0o600); err != nil {
		return err
	}
	_ = os.Chmod(SidecarPath(outPath), 0o600)
	return nil
}

func addFile(tw *tar.Writer, src string, fe FileEntry) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	hdr := &tar.Header{Name: "files/" + fe.Path, Mode: 0o644, Size: fe.Size, ModTime: fe.ModTime, Format: tar.FormatPAX}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	n, err := io.Copy(tw, in)
	if err == nil && n != fe.Size {
		err = fmt.Errorf("%s changed size while archiving", src)
	}
	return err
}

type reader struct {
	f  *os.File
	zr *zstd.Decoder
	tr *tar.Reader
}

func open(p string) (*reader, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	zr, err := zstd.NewReader(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	return &reader{f: f, zr: zr, tr: tar.NewReader(zr)}, nil
}

func (r *reader) close() { r.zr.Close(); r.f.Close() }

func (r *reader) manifest() (*Manifest, error) {
	hdr, err := r.tr.Next()
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	if hdr.Name != "manifest.json" {
		return nil, errors.New("not a SessionBridge archive: first entry is not manifest.json")
	}
	var m Manifest
	if err := json.NewDecoder(io.LimitReader(r.tr, 64<<20)).Decode(&m); err != nil {
		return nil, err
	}
	if m.Format != Format {
		return nil, fmt.Errorf("unsupported archive format %q", m.Format)
	}
	return &m, nil
}

// ReadManifest returns the manifest from inside the archive (authoritative, not the sidecar).
func ReadManifest(p string) (*Manifest, error) {
	r, err := open(p)
	if err != nil {
		return nil, err
	}
	defer r.close()
	return r.manifest()
}

// ReadSidecarOrManifest reads the fast <name>.manifest.json sidecar when valid, falling back
// to reading manifest.json inside the archive. Returns (manifest, fromSidecar, err).
func ReadSidecarOrManifest(archivePath string) (*Manifest, bool, error) {
	if b, err := os.ReadFile(SidecarPath(archivePath)); err == nil {
		var m Manifest
		if json.Unmarshal(b, &m) == nil && m.Format == Format {
			return &m, true, nil
		}
	}
	m, err := ReadManifest(archivePath)
	return m, false, err
}

// Extract verifies and unpacks files for which want(entry) is true into dstDir/<entry.Path>.
// Every archived file is hashed (selected or not) so Extract doubles as Verify.
func Extract(p, dstDir string, want func(FileEntry) bool) (*Manifest, error) {
	return ExtractWithProgress(p, dstDir, want, nil)
}

// ExtractWithProgress verifies and unpacks matching entries while emitting progress events.
func ExtractWithProgress(p, dstDir string, want func(FileEntry) bool, prog progress.Func) (*Manifest, error) {
	r, err := open(p)
	if err != nil {
		return nil, err
	}
	defer r.close()
	m, err := r.manifest()
	if err != nil {
		return nil, err
	}
	byPath := map[string]FileEntry{}
	var totalBytes int64
	for _, fe := range m.Files {
		if err := SafeRel(fe.Path); err != nil {
			return nil, err
		}
		byPath[fe.Path] = fe
		totalBytes += fe.Size
	}
	stage := "Verifying"
	if dstDir != "" {
		stage = "Extracting"
	}
	seen := map[string]bool{}
	var doneBytes int64
	idx := 0
	for {
		hdr, err := r.tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		name := strings.TrimPrefix(hdr.Name, "files/")
		fe, ok := byPath[name]
		if !ok || hdr.Typeflag != tar.TypeReg || seen[name] {
			return nil, fmt.Errorf("unexpected archive entry %q", hdr.Name)
		}
		seen[name] = true
		idx++
		progress.Emit(prog, progress.Event{
			Stage:      stage,
			Index:      idx,
			Total:      len(byPath),
			BytesDone:  doneBytes,
			BytesTotal: totalBytes,
			Label:      name,
		})
		h := sha256.New()
		var w io.Writer = h
		var out *os.File
		if want != nil && want(fe) && dstDir != "" {
			dst := filepath.Join(dstDir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
				return nil, err
			}
			// owner-only: staged files can hold conversations and restored secrets
			if out, err = os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600); err != nil {
				return nil, err
			}
			w = io.MultiWriter(h, out)
		}
		_, err = io.Copy(w, r.tr)
		if out != nil {
			if cerr := out.Close(); err == nil {
				err = cerr
			}
			if err == nil {
				os.Chtimes(out.Name(), fe.ModTime, fe.ModTime)
			}
		}
		if err != nil {
			return nil, err
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != fe.SHA256 {
			return nil, fmt.Errorf("checksum mismatch for %s", name)
		}
		doneBytes += fe.Size
	}
	if len(seen) != len(byPath) {
		return nil, fmt.Errorf("archive truncated: %d of %d files present", len(seen), len(byPath))
	}
	progress.Emit(prog, progress.Event{
		Stage:      stage,
		Index:      len(byPath),
		Total:      len(byPath),
		BytesDone:  totalBytes,
		BytesTotal: totalBytes,
		Label:      filepath.Base(p),
	})
	return m, nil
}

// Read streams the wanted files to fn without unpacking anything, and stops once all were seen.
// Each one's checksum is verified, after fn has read it.
func Read(p string, want map[string]bool, fn func(FileEntry, io.Reader) error) error {
	r, err := open(p)
	if err != nil {
		return err
	}
	defer r.close()
	m, err := r.manifest()
	if err != nil {
		return err
	}
	byPath := map[string]FileEntry{}
	for _, fe := range m.Files {
		if want[fe.Path] {
			byPath[fe.Path] = fe
		}
	}
	for len(byPath) > 0 {
		hdr, err := r.tr.Next()
		if err == io.EOF {
			return fmt.Errorf("archive truncated: %d listed files missing", len(byPath))
		}
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(hdr.Name, "files/")
		fe, ok := byPath[name]
		if !ok {
			continue
		}
		delete(byPath, name)
		h := sha256.New()
		tee := io.TeeReader(r.tr, h)
		if err := fn(fe, tee); err != nil {
			return err
		}
		if _, err := io.Copy(io.Discard, tee); err != nil {
			return err
		}
		if hex.EncodeToString(h.Sum(nil)) != fe.SHA256 {
			return fmt.Errorf("checksum mismatch for %s", name)
		}
	}
	return nil
}

// Verify checks every file's checksum without writing anything.
func Verify(p string) (*Manifest, error) { return Extract(p, "", nil) }

// VerifyWithProgress checks every file's checksum while reporting progress.
func VerifyWithProgress(p string, prog progress.Func) (*Manifest, error) {
	return ExtractWithProgress(p, "", nil, prog)
}
