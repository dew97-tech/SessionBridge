package archive

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func stage(t *testing.T, files map[string]string) (string, *Manifest) {
	t.Helper()
	dir := t.TempDir()
	m := &Manifest{Format: Format, CreatedUTC: time.Now().UTC(), OS: "test"}
	for p, body := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte(body), 0o644)
		n, h, _ := HashFile(full)
		m.Files = append(m.Files, FileEntry{Path: p, Size: n, SHA256: h, Kind: KindFile, ModTime: time.Unix(1700000000, 0)})
	}
	return dir, m
}

func TestRoundTrip(t *testing.T) {
	dir, m := stage(t, map[string]string{"antigravity/data/brain/a b/x.md": "hello", "claude-code/home/history.jsonl": "{}\n"})
	out := filepath.Join(t.TempDir(), "b"+Ext)
	if err := Write(out, dir, m); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(SidecarPath(out)); err != nil {
		t.Fatal("sidecar manifest missing")
	}
	if _, err := os.Stat(out + ".partial"); err == nil {
		t.Fatal("partial file left behind")
	}
	dst := t.TempDir()
	got, err := Extract(out, dst, func(f FileEntry) bool { return strings.HasPrefix(f.Path, "antigravity/") })
	if err != nil || len(got.Files) != 2 {
		t.Fatalf("extract: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dst, "antigravity", "data", "brain", "a b", "x.md"))
	if err != nil || string(b) != "hello" {
		t.Fatalf("content: %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(dst, "claude-code")); err == nil {
		t.Fatal("unselected file was extracted")
	}
}

func TestExtractIsOwnerOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permission bits")
	}
	dir, m := stage(t, map[string]string{"p/r/f.txt": "x"})
	out := filepath.Join(t.TempDir(), "b"+Ext)
	if err := Write(out, dir, m); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if _, err := Extract(out, dst, func(FileEntry) bool { return true }); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]os.FileMode{"p/r/f.txt": 0o600, "p/r": 0o700} {
		st, err := os.Stat(filepath.Join(dst, filepath.FromSlash(p)))
		if err != nil || st.Mode().Perm() != want {
			t.Errorf("%s: mode %v err %v, want %o", p, st, err, want)
		}
	}
}

func TestTamperDetected(t *testing.T) {
	dir, m := stage(t, map[string]string{"p/r/f.txt": "original"})
	m.Files[0].SHA256 = strings.Repeat("0", 64)
	out := filepath.Join(t.TempDir(), "b"+Ext)
	if err := Write(out, dir, m); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(out); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("want checksum mismatch, got %v", err)
	}
}

func TestSafeRel(t *testing.T) {
	for _, bad := range []string{"../x", "a/../../x", "/etc/passwd", `C:\x`, "C:/x", `a\b`, "a//b", ""} {
		if SafeRel(bad) == nil {
			t.Errorf("SafeRel(%q) accepted", bad)
		}
	}
	if err := SafeRel("antigravity/data/brain/x"); err != nil {
		t.Error(err)
	}
}

func TestArchiveFilesAreOwnerOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX modes")
	}
	stage := t.TempDir()
	if err := os.WriteFile(filepath.Join(stage, "f"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	sz, h, _ := HashFile(filepath.Join(stage, "f"))
	out := filepath.Join(t.TempDir(), "new", "a"+Ext)
	if err := Write(out, stage, &Manifest{Format: Format, Files: []FileEntry{{Path: "f", Size: sz, SHA256: h}}}); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]os.FileMode{out: 0o600, SidecarPath(out): 0o600, filepath.Dir(out): 0o700} {
		if st, err := os.Stat(p); err != nil || st.Mode().Perm() != want {
			t.Errorf("%s: %v %v", p, st.Mode(), err)
		}
	}
}
