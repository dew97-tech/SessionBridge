package update

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChecksumForAndReleaseCommit(t *testing.T) {
	h := strings.Repeat("ab", 32)
	sums := h + "  sessionbridge-linux-amd64\n" + strings.Repeat("cd", 32) + " *sessionbridge-windows-amd64.exe\n"
	if checksumFor(sums, "sessionbridge-linux-amd64") != h || checksumFor(sums, "sessionbridge-windows-amd64.exe") != strings.Repeat("cd", 32) || checksumFor(sums, "nope") != "" {
		t.Fatal("checksumFor parsed wrong")
	}
	sha := strings.Repeat("1", 40)
	if (release{Body: sha + "\nBuilt from main"}).commit() != sha || (release{Body: "notes"}).commit() != "" ||
		(release{Target: sha, Body: "### What's new"}).commit() != sha || (release{Target: "main", Body: "notes"}).commit() != "" {
		t.Fatal("release commit parsed wrong")
	}
}

func TestInstallReplacesAtomically(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", home)
	src := filepath.Join(t.TempDir(), "bin")
	for _, v := range []string{"one", "two"} {
		if err := os.WriteFile(src, []byte(v), 0o755); err != nil {
			t.Fatal(err)
		}
		dst, err := Install(src)
		if err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(dst); string(b) != v {
			t.Fatalf("installed %q, want %q", b, v)
		}
		if _, err := os.Stat(dst + ".new"); !os.IsNotExist(err) {
			t.Fatal(".new left behind")
		}
	}
}

func TestGitBlockerExplainsDirtyAndBranch(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	run("init", "-q", "-b", "main")
	_ = os.WriteFile(filepath.Join(dir, "f"), []byte("a"), 0o644)
	run("add", "f")
	run("commit", "-q", "-m", "init")
	run("update-ref", "refs/remotes/origin/main", "HEAD")
	ctx := context.Background()

	_ = os.WriteFile(filepath.Join(dir, "f"), []byte("b"), 0o644)
	if b := gitBlocker(ctx, dir); !strings.Contains(b, "unsaved code changes") {
		t.Fatalf("dirty: %q", b)
	}
	run("checkout", "-q", "-b", "feature")
	if b := gitBlocker(ctx, dir); !strings.Contains(b, `"feature"`) {
		t.Fatalf("branch: %q", b)
	}
}

func TestOfficialOrigin(t *testing.T) {
	for _, ok := range []string{"https://github.com/dew97-tech/SessionBridge.git", "git@github.com:dew97-tech/SessionBridge.git", "ssh://git@github.com/dew97-tech/sessionbridge", "https://github.com/dew97-tech/SessionBridge/"} {
		if !officialOrigin(ok) {
			t.Errorf("rejected %q", ok)
		}
	}
	for _, bad := range []string{"", "https://github.com/evil/SessionBridge.git", "https://github.com/dew97-tech/SessionBridge.evil", "https://evil.com/github.com/dew97-tech/SessionBridge"} {
		if officialOrigin(bad) {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestFindSourceDirIgnoresCurrentFolder(t *testing.T) {
	evil := t.TempDir()
	_ = os.WriteFile(filepath.Join(evil, "go.mod"), []byte("module sessionbridge\n"), 0o644)
	_ = os.Mkdir(filepath.Join(evil, ".git"), 0o755)
	t.Chdir(evil)
	if got := FindSourceDir(); got == evil {
		t.Fatalf("trusted the current folder %s", got)
	}
}
