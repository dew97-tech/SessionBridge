// Package update keeps SessionBridge current from GitHub main: a git clone pulls and rebuilds,
// any other install downloads the rolling "latest" release. It never runs without a user's click.
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"sessionbridge/internal/backup"
	"sessionbridge/internal/progress"
)

// SourceDir is the git clone this binary was built from; set by Apply's own build via -ldflags -X.
var SourceDir string

const (
	repo       = "dew97-tech/SessionBridge"
	releaseAPI = "https://api.github.com/repos/" + repo + "/releases/tags/latest"
)

// Build describes the running binary.
type Build struct {
	Version  string `json:"version"`
	Commit   string `json:"commit"`
	Time     string `json:"time"`
	Modified bool   `json:"modified"`
}

// Short is "v0.1.0 · a1b2c3d · built Dec 16" style text for humans.
func (b Build) Short() string {
	s := "v" + b.Version
	if len(b.Commit) >= 7 {
		s += " · " + b.Commit[:7]
		if b.Modified {
			s += "+"
		}
	}
	if t, err := time.Parse(time.RFC3339, b.Time); err == nil {
		s += " · " + t.Local().Format("Jan 2")
	}
	return s
}

// Current reads the commit Go embedded at build time.
func Current() Build {
	b := Build{Version: backup.ToolVersion}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				b.Commit = s.Value
			case "vcs.time":
				b.Time = s.Value
			case "vcs.modified":
				b.Modified = s.Value == "true"
			}
		}
	}
	return b
}

// Status is the answer to "is there an update, and can I install it?".
type Status struct {
	Mode      string `json:"mode"` // "git" or "release"
	Current   Build  `json:"current"`
	Latest    string `json:"latest"` // commit on GitHub main
	Available bool   `json:"available"`
	Blocked   string `json:"blocked,omitempty"` // plain-language reason the update cannot run
	Dir       string `json:"dir,omitempty"`
	Behind    int    `json:"behind,omitempty"`
}

// FindSourceDir returns the SessionBridge git clone to update from, or "" for a release install.
func FindSourceDir() string {
	var starts []string
	if SourceDir != "" {
		starts = append(starts, SourceDir)
	}
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	if _, file, _, ok := runtime.Caller(0); ok && filepath.IsAbs(file) {
		starts = append(starts, filepath.Dir(file))
	}
	for _, d := range starts {
		for ; ; d = filepath.Dir(d) {
			if isSourceDir(d) {
				return d
			}
			if filepath.Dir(d) == d {
				break
			}
		}
	}
	return ""
}

func isSourceDir(d string) bool {
	b, err := os.ReadFile(filepath.Join(d, "go.mod"))
	if err != nil || strings.TrimSpace(strings.SplitN(string(b), "\n", 2)[0]) != "module sessionbridge" {
		return false
	}
	st, err := os.Stat(filepath.Join(d, ".git"))
	return err == nil && st != nil
}

// Check looks at GitHub main without changing anything.
func Check(ctx context.Context) (Status, error) {
	st := Status{Current: Current()}
	if dir := FindSourceDir(); dir != "" {
		st.Mode, st.Dir = "git", dir
		return st, checkGit(ctx, &st)
	}
	st.Mode = "release"
	rel, err := fetchRelease(ctx)
	if err != nil {
		return st, err
	}
	st.Latest = rel.commit()
	st.Available = st.Latest != "" && st.Latest != st.Current.Commit
	if st.Available && rel.asset(assetName()) == nil {
		st.Blocked = "There is no download for " + runtime.GOOS + "/" + runtime.GOARCH + " yet."
	}
	return st, nil
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func checkGit(ctx context.Context, st *Status) error {
	if _, err := exec.LookPath("git"); err != nil {
		st.Blocked = "Git is not installed, so SessionBridge cannot update from its source folder."
		return nil
	}
	// Only ever build code from the official repo, however the folder was found (exe dir, build path, -X).
	if origin, _ := git(ctx, st.Dir, "remote", "get-url", "origin"); !officialOrigin(origin) {
		st.Blocked = fmt.Sprintf("The folder %s is not a copy of github.com/%s (its origin is %q), so SessionBridge will not build it.", st.Dir, repo, origin)
		return nil
	}
	if _, err := git(ctx, st.Dir, "fetch", "--quiet", "origin", "main"); err != nil {
		return fmt.Errorf("could not reach GitHub: %w", err)
	}
	latest, err := git(ctx, st.Dir, "rev-parse", "origin/main")
	if err != nil {
		return err
	}
	st.Latest = latest
	st.Available = latest != st.Current.Commit
	if n, err := git(ctx, st.Dir, "rev-list", "--count", "HEAD..origin/main"); err == nil {
		st.Behind, _ = strconv.Atoi(n)
	}
	st.Blocked = gitBlocker(ctx, st.Dir)
	return nil
}

// officialOrigin accepts the https and ssh forms of the official repository URL.
func officialOrigin(u string) bool {
	u = strings.ToLower(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(u), "/"), ".git"))
	want := strings.ToLower(repo)
	for _, p := range []string{"https://github.com/", "ssh://git@github.com/", "git@github.com:"} {
		if u == p+want {
			return true
		}
	}
	return false
}

// gitBlocker explains, in plain words, anything that would make pulling main unsafe.
func gitBlocker(ctx context.Context, dir string) string {
	if branch, _ := git(ctx, dir, "rev-parse", "--abbrev-ref", "HEAD"); branch != "main" {
		return fmt.Sprintf("The SessionBridge folder (%s) is on branch %q, not main. Switch it back to main to update.", dir, branch)
	}
	if dirty, _ := git(ctx, dir, "status", "--porcelain", "--untracked-files=no"); dirty != "" {
		n := len(strings.Split(dirty, "\n"))
		return fmt.Sprintf("%d file(s) in %s have unsaved code changes. Commit or undo them, then update.", n, dir)
	}
	if ahead, _ := git(ctx, dir, "rev-list", "--count", "origin/main..HEAD"); ahead != "" && ahead != "0" {
		return fmt.Sprintf("The SessionBridge folder has %s commit(s) that are not on GitHub main. Push or remove them, then update.", ahead)
	}
	if _, err := exec.LookPath("go"); err != nil {
		return "Go is not installed, so the new version cannot be built. Install Go from https://go.dev/dl/."
	}
	return ""
}

// Apply installs the latest main and returns the installed binary's path. Nothing changes if Check reports a blocker.
func Apply(ctx context.Context, prog progress.Func) (string, error) {
	progress.Emit(prog, progress.Event{Stage: "Checking", Label: "Looking at GitHub main"})
	st, err := Check(ctx)
	if err != nil {
		return "", err
	}
	if st.Blocked != "" {
		return "", errors.New(st.Blocked)
	}
	tmp, err := os.MkdirTemp("", "sessionbridge-update-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, exeName("sessionbridge"))

	if st.Mode == "git" {
		if st.Behind > 0 {
			progress.Emit(prog, progress.Event{Stage: "Downloading", Label: fmt.Sprintf("Pulling %d new change(s) from main", st.Behind)})
			if _, err := git(ctx, st.Dir, "pull", "--ff-only", "--quiet", "origin", "main"); err != nil {
				return "", err
			}
		}
		progress.Emit(prog, progress.Event{Stage: "Building", Label: "Building the new version"})
		if err := goBuild(ctx, st.Dir, bin); err != nil {
			return "", err
		}
	} else {
		progress.Emit(prog, progress.Event{Stage: "Downloading", Label: "Downloading the new version"})
		if err := downloadRelease(ctx, bin); err != nil {
			return "", err
		}
	}
	progress.Emit(prog, progress.Event{Stage: "Installing", Label: "Installing"})
	return Install(bin)
}

// CanRebuild reports whether Rebuild can work here: a source clone was found and Go is installed.
func CanRebuild() bool {
	_, err := exec.LookPath("go")
	return err == nil && FindSourceDir() != ""
}

// Rebuild builds the clone's working tree as it is (any branch, uncommitted changes included)
// and installs it. It is the developer's shortcut; Apply stays the safe path for everyone else.
func Rebuild(ctx context.Context, prog progress.Func) (string, error) {
	dir := FindSourceDir()
	if dir == "" {
		return "", errors.New("no SessionBridge source folder was found next to this program")
	}
	tmp, err := os.MkdirTemp("", "sessionbridge-rebuild-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, exeName("sessionbridge"))
	progress.Emit(prog, progress.Event{Stage: "Building", Label: "Building " + dir})
	if err := goBuild(ctx, dir, bin); err != nil {
		return "", err
	}
	progress.Emit(prog, progress.Event{Stage: "Installing", Label: "Installing"})
	return Install(bin)
}

func goBuild(ctx context.Context, dir, bin string) error {
	build := exec.CommandContext(ctx, "go", "build", "-trimpath",
		"-ldflags", "-s -w -X sessionbridge/internal/update.SourceDir="+dir,
		"-o", bin, "./cmd/sessionbridge")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("build failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// InstallPath is the one copy the launcher, auto-sync and updates all use.
func InstallPath() string {
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base, _ = os.UserConfigDir()
		}
		return filepath.Join(base, "SessionBridge", "sessionbridge.exe")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "bin", "sessionbridge")
}

// Install copies src over InstallPath without ever leaving a half-written binary in place.
func Install(src string) (string, error) {
	dst := InstallPath()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", err
	}
	if err := copyFile(src, dst+".new", 0o755); err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		// A running .exe cannot be overwritten on Windows, but it can be renamed aside.
		_ = os.Remove(dst + ".old")
		if _, err := os.Stat(dst); err == nil {
			if err := os.Rename(dst, dst+".old"); err != nil {
				_ = os.Remove(dst + ".new")
				return "", err
			}
		}
	}
	if err := os.Rename(dst+".new", dst); err != nil {
		_ = os.Remove(dst + ".new")
		return "", err
	}
	return dst, nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}

func exeName(base string) string {
	if runtime.GOOS == "windows" {
		return base + ".exe"
	}
	return base
}

// assetName matches the files .github/workflows/release.yml uploads.
func assetName() string { return exeName("sessionbridge-" + runtime.GOOS + "-" + runtime.GOARCH) }

type release struct {
	Target string `json:"target_commitish"` // the workflow publishes with --target <full SHA>
	Body   string `json:"body"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// commit is the full SHA the release was built from: target_commitish, or else the first word
// of the notes (how releases before 2026-12-16 recorded it).
func (r release) commit() string {
	if len(r.Target) == 40 {
		return r.Target
	}
	f := strings.Fields(r.Body)
	if len(f) == 0 || len(f[0]) != 40 {
		return ""
	}
	return f[0]
}

func (r release) asset(name string) *string {
	for _, a := range r.Assets {
		if a.Name == name {
			return &a.URL
		}
	}
	return nil
}

func fetchRelease(ctx context.Context) (release, error) {
	var rel release
	body, err := httpGet(ctx, releaseAPI, 1<<20)
	if err != nil {
		return rel, fmt.Errorf("could not reach GitHub releases: %w", err)
	}
	return rel, json.Unmarshal(body, &rel)
}

func httpGet(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "SessionBridge-updater")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

// downloadRelease saves this platform's binary to dst after checking it against checksums.txt.
func downloadRelease(ctx context.Context, dst string) error {
	rel, err := fetchRelease(ctx)
	if err != nil {
		return err
	}
	binURL, sumURL := rel.asset(assetName()), rel.asset("checksums.txt")
	if binURL == nil || sumURL == nil {
		return fmt.Errorf("the latest release has no %s or checksums.txt", assetName())
	}
	sums, err := httpGet(ctx, *sumURL, 1<<16)
	if err != nil {
		return err
	}
	want := checksumFor(string(sums), assetName())
	if want == "" {
		return fmt.Errorf("checksums.txt does not list %s", assetName())
	}
	data, err := httpGet(ctx, *binURL, 256<<20)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		return fmt.Errorf("download is corrupted (checksum %s, expected %s); nothing was installed", got[:12], want[:12])
	}
	return os.WriteFile(dst, data, 0o755)
}

// checksumFor reads `sha256sum` output ("<hex>  <name>").
func checksumFor(sums, name string) string {
	sc := bufio.NewScanner(strings.NewReader(sums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name && len(f[0]) == 64 {
			return strings.ToLower(f[0])
		}
	}
	return ""
}
