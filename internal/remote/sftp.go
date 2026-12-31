package remote

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/config"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/progress"
)

// EncryptedExt is appended to encrypted remote archives.
const EncryptedExt = ".enc"

// SharedPathMapName is the remote filename storing merged Windows<->Linux path mappings.
const SharedPathMapName = "shared-pathmap.json"

// TestResult describes the outcome of TestConnection.
type TestResult struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	RemoteDir   string `json:"remote_dir"`
	Fingerprint string `json:"fingerprint"`
	Writable    bool   `json:"writable"`
	LatencyMs   int64  `json:"latency_ms"`
	ClockAhead  int64  `json:"clock_ahead"` // seconds this computer is ahead of the server; negative when behind
}

// RemoteArchive describes one archive stored on the your server shared folder.
type RemoteArchive struct {
	Name      string            `json:"name"`
	Remote    string            `json:"remote_path"`
	Size      int64             `json:"size"`
	ModTime   time.Time         `json:"mod_time"`
	Encrypted bool              `json:"encrypted"`
	Locked    bool              `json:"locked,omitempty"`
	Manifest  *archive.Manifest `json:"manifest,omitempty"`
}

var ErrPlainArchive = errors.New("this server backup is not encrypted, but encryption is turned on")

// Client wraps an SFTP connection configuration to a HostTier KVM VPC.
type Client struct {
	cfg            config.RemoteConfig
	secrets        config.Secrets
	knownHostsPath string
}

// NewClient creates a remote SFTP client from config and secrets.
func NewClient(cfg config.RemoteConfig, secrets config.Secrets, knownHostsPath string) (*Client, error) {
	if strings.TrimSpace(cfg.Host) == "" {
		return nil, errors.New("the server address is not configured")
	}
	if strings.TrimSpace(cfg.User) == "" {
		return nil, errors.New("the server username is not configured")
	}
	if cfg.Port <= 0 {
		cfg.Port = 22
	}
	if cfg.RemoteDir == "" {
		cfg.RemoteDir = "/backups/sessionbridge"
	}
	return &Client{cfg: cfg, secrets: secrets, knownHostsPath: knownHostsPath}, nil
}

func (c *Client) dial(ctx context.Context) (*ssh.Client, *sftp.Client, string, error) {
	var auths []ssh.AuthMethod
	if c.cfg.Auth == "key" && c.cfg.KeyPath != "" {
		keyBytes, err := os.ReadFile(expandHome(c.cfg.KeyPath))
		if err != nil {
			return nil, nil, "", fmt.Errorf("read SSH key %s: %w", c.cfg.KeyPath, err)
		}
		var signer ssh.Signer
		if c.secrets.RemoteKeyPassphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(c.secrets.RemoteKeyPassphrase))
		} else {
			signer, err = ssh.ParsePrivateKey(keyBytes)
		}
		if err != nil {
			return nil, nil, "", fmt.Errorf("parse SSH key: %w", err)
		}
		auths = append(auths, ssh.PublicKeys(signer))
	}
	if c.secrets.RemotePassword != "" {
		pw := c.secrets.RemotePassword
		auths = append(auths,
			ssh.Password(pw),
			ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
				ans := make([]string, len(questions))
				for i := range questions {
					ans[i] = pw
				}
				return ans, nil
			}),
		)
	}
	if len(auths) == 0 {
		return nil, nil, "", errors.New("no SSH password or private key configured for your server")
	}

	var hostFP string
	hostCallback := func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		hostFP = ssh.FingerprintSHA256(key)
		return verifyOrRecordHostKey(c.knownHostsPath, hostname, key)
	}

	addr := fmt.Sprintf("%s:%d", c.cfg.Host, c.cfg.Port)
	known, err := readHostKeys(c.knownHostsPath, addr)
	if err != nil {
		return nil, nil, "", err
	}
	sshCfg := &ssh.ClientConfig{
		User:              c.cfg.User,
		Auth:              auths,
		HostKeyCallback:   hostCallback,
		HostKeyAlgorithms: hostKeyAlgorithms(known),
		Timeout:           15 * time.Second,
	}

	var d net.Dialer
	d.Timeout = 15 * time.Second
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, nil, "", fmt.Errorf("connect to %s: %w", addr, err)
	}
	// ssh.ClientConfig.Timeout covers only the TCP connect, so bound the rest of the setup here.
	conn = &stallConn{Conn: conn}
	setup, cancel := context.WithTimeout(ctx, setupTimeout)
	defer cancel()
	stop := context.AfterFunc(setup, func() { _ = conn.Close() })
	defer stop()
	cConn, chans, reqs, err := ssh.NewClientConn(conn, addr, sshCfg)
	if err != nil {
		_ = conn.Close()
		if setup.Err() != nil {
			err = fmt.Errorf("the server did not answer in time: %w", setup.Err())
		}
		return nil, nil, "", fmt.Errorf("SSH handshake with %s failed: %w", addr, err)
	}
	sc := ssh.NewClient(cConn, chans, reqs)
	fc, err := sftp.NewClient(sc)
	if err != nil {
		_ = sc.Close()
		if setup.Err() != nil {
			err = fmt.Errorf("the server did not answer in time: %w", setup.Err())
		}
		return nil, nil, "", fmt.Errorf("SFTP subsystem on %s failed: %w", addr, err)
	}
	return sc, fc, hostFP, nil
}

// setupTimeout bounds the SSH handshake, login and SFTP start; stallTimeout is how long an open
// connection may stay silent. Both are vars so tests can shorten them.
var (
	setupTimeout = 20 * time.Second
	stallTimeout = 2 * time.Minute
)

// stallConn gives up on a connection that has gone silent. Every operation waits for the server's
// answers, so a long transfer keeps extending the limit and only a dead one reaches it.
type stallConn struct{ net.Conn }

func (c *stallConn) Read(b []byte) (int, error) {
	_ = c.Conn.SetReadDeadline(time.Now().Add(stallTimeout))
	return c.Conn.Read(b)
}

func (c *stallConn) Write(b []byte) (int, error) {
	_ = c.Conn.SetWriteDeadline(time.Now().Add(stallTimeout))
	return c.Conn.Write(b)
}

// TestConnection verifies SSH authentication, host key trust, remote directory creation, and writeability.
func (c *Client) TestConnection(ctx context.Context) (*TestResult, error) {
	start := time.Now()
	sc, fc, fp, err := c.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer sc.Close()
	defer fc.Close()

	if err := ensureRemoteDir(fc, c.cfg.RemoteDir); err != nil {
		return nil, fmt.Errorf("create remote directory %s: %w", c.cfg.RemoteDir, err)
	}
	probe := path.Join(c.cfg.RemoteDir, ".sb-writecheck-"+fmt.Sprintf("%d", time.Now().UnixNano()))
	writable := false
	var offset time.Duration
	if f, err := fc.Create(probe); err == nil {
		_ = f.Close()
		// The server stamps the new file with its own clock, which every computer can be compared to.
		if st, err := fc.Stat(probe); err == nil {
			offset = localNow().Sub(st.ModTime()).Round(time.Second)
		}
		_ = fc.Remove(probe)
		writable = true
	}
	return &TestResult{
		Host:        c.cfg.Host,
		Port:        c.cfg.Port,
		RemoteDir:   c.cfg.RemoteDir,
		Fingerprint: fp,
		Writable:    writable,
		LatencyMs:   time.Since(start).Milliseconds(),
		ClockAhead:  int64(offset / time.Second),
	}, nil
}

// localNow is this computer's clock; a var so tests can set it wrong.
var localNow = time.Now

// List enumerates archives in RemoteDir and downloads only small *.manifest.json sidecars (cached locally).
func (c *Client) List(ctx context.Context, cacheDir string) ([]RemoteArchive, error) {
	sc, fc, _, err := c.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer sc.Close()
	defer fc.Close()

	entries, err := fc.ReadDir(c.cfg.RemoteDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("list %s: %w", c.cfg.RemoteDir, err)
	}

	sidecarSet := map[string]os.FileInfo{}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".manifest.json") {
			sidecarSet[e.Name()] = e
		}
	}

	var out []RemoteArchive
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if err := ValidateName(name); err != nil {
			continue
		}
		isEnc := strings.HasSuffix(name, archive.Ext+EncryptedExt)
		isPlain := strings.HasSuffix(name, archive.Ext)
		if !isPlain && !isEnc {
			continue
		}
		baseArchiveName := strings.TrimSuffix(name, EncryptedExt)
		sidecarName := archive.SidecarPath(baseArchiveName)
		ra := RemoteArchive{
			Name:      name,
			Remote:    path.Join(c.cfg.RemoteDir, name),
			Size:      e.Size(),
			ModTime:   e.ModTime().UTC(),
			Encrypted: isEnc,
		}
		if scInfo, ok := sidecarSet[sidecarName]; ok {
			ra.Manifest, ra.Locked = c.fetchCachedSidecar(fc, path.Join(c.cfg.RemoteDir, sidecarName), cacheDir, sidecarName, scInfo)
		}
		out = append(out, ra)
	}
	sort.Slice(out, func(i, j int) bool {
		ti, tj := out[i].ModTime, out[j].ModTime
		if out[i].Manifest != nil {
			ti = out[i].Manifest.CreatedUTC
		}
		if out[j].Manifest != nil {
			tj = out[j].Manifest.CreatedUTC
		}
		return ti.After(tj)
	})
	return out, nil
}

func (c *Client) fetchCachedSidecar(fc *sftp.Client, remotePath, cacheDir, name string, info os.FileInfo) (m *archive.Manifest, locked bool) {
	cacheFile := ""
	if cacheDir != "" {
		cacheFile = filepath.Join(cacheDir, fmt.Sprintf("%s.%d.%d", name, info.Size(), info.ModTime().Unix()))
		if b, err := os.ReadFile(cacheFile); err == nil && json.Unmarshal(b, &m) == nil {
			return m, false
		}
	}
	rf, err := fc.Open(remotePath)
	if err != nil {
		return nil, false
	}
	defer rf.Close()
	b, err := io.ReadAll(io.LimitReader(rf, 16<<20))
	if err != nil {
		return nil, false
	}
	if IsEncrypted(b) {
		if b, err = DecryptBytes(b, c.secrets.ArchivePassphrase); err != nil {
			return nil, true
		}
	}
	m = nil
	if json.Unmarshal(b, &m) != nil {
		return nil, false
	}
	if cacheFile != "" {
		_ = os.MkdirAll(cacheDir, 0o700)
		_ = os.WriteFile(cacheFile, b, 0o600)
	}
	return m, false
}

// Upload transfers localArchivePath (and its manifest sidecar) atomically to RemoteDir.
// If c.cfg.Encrypt is true, it encrypts with c.secrets.ArchivePassphrase first.
func (c *Client) Upload(ctx context.Context, localArchivePath string, prog progress.Func) (string, error) {
	uploadSrc := localArchivePath
	remoteName := filepath.Base(localArchivePath)
	if c.cfg.Encrypt {
		tmpEnc, err := os.CreateTemp("", "sessionbridge-enc-*.tar.zst.enc")
		if err != nil {
			return "", err
		}
		encPath := tmpEnc.Name()
		_ = tmpEnc.Close()
		defer os.Remove(encPath)
		progress.Emit(prog, progress.Event{Stage: "Encrypting", Label: remoteName})
		if err := EncryptFile(localArchivePath, encPath, c.secrets.ArchivePassphrase); err != nil {
			return "", err
		}
		uploadSrc = encPath
		remoteName += EncryptedExt
	}

	sc, fc, _, err := c.dial(ctx)
	if err != nil {
		return "", err
	}
	defer sc.Close()
	defer fc.Close()

	if err := ensureRemoteDir(fc, c.cfg.RemoteDir); err != nil {
		return "", fmt.Errorf("create remote dir: %w", err)
	}

	remotePath := path.Join(c.cfg.RemoteDir, remoteName)
	partialPath := remotePath + ".partial"
	if err := uploadOne(fc, uploadSrc, partialPath, remoteName, prog); err != nil {
		_ = fc.Remove(partialPath)
		return "", err
	}
	if err := replaceRemote(fc, partialPath, remotePath); err != nil {
		_ = fc.Remove(partialPath)
		return "", fmt.Errorf("finalize remote upload: %w", err)
	}

	// Upload sidecar manifest for fast remote browsing.
	localSidecar := archive.SidecarPath(localArchivePath)
	if _, err := os.Stat(localSidecar); err == nil {
		sidecarSrc := localSidecar
		var encErr error
		if c.cfg.Encrypt {
			sidecarSrc = uploadSrc + ".manifest"
			defer os.Remove(sidecarSrc)
			encErr = EncryptFile(localSidecar, sidecarSrc, c.secrets.ArchivePassphrase)
		}
		remoteSidecar := path.Join(c.cfg.RemoteDir, archive.SidecarPath(filepath.Base(localArchivePath)))
		if encErr == nil && uploadOne(fc, sidecarSrc, remoteSidecar+".partial", filepath.Base(remoteSidecar), nil) == nil {
			_ = replaceRemote(fc, remoteSidecar+".partial", remoteSidecar)
		}
	}

	if c.cfg.KeepLast > 0 {
		c.enforceRetention(fc)
	}
	return remotePath, nil
}

func ensureRemoteDir(fc *sftp.Client, dir string) error {
	if _, err := fc.Stat(dir); err == nil {
		return nil
	}
	if err := fc.MkdirAll(dir); err != nil {
		return err
	}
	_ = fc.Chmod(dir, 0o700)
	return nil
}

func restrictToOwner(fc *sftp.Client, file string) {
	if dir, err := fc.Stat(path.Dir(file)); err == nil && dir.Mode().Perm()&0o020 == 0 {
		_ = fc.Chmod(file, 0o600)
	}
}

func replaceRemote(fc *sftp.Client, from, to string) error {
	if _, ok := fc.HasExtension("posix-rename@openssh.com"); ok {
		return fc.PosixRename(from, to)
	}
	old := to + ".old"
	if _, err := fc.Stat(to); err != nil {
		return fc.Rename(from, to)
	}
	_ = fc.Remove(old)
	if err := fc.Rename(to, old); err != nil {
		return err
	}
	if err := fc.Rename(from, to); err != nil {
		_ = fc.Rename(old, to)
		return err
	}
	_ = fc.Remove(old)
	return nil
}

func uploadOne(fc *sftp.Client, localPath, remotePath, label string, prog progress.Func) error {
	in, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := fc.Create(remotePath)
	if err != nil {
		return err
	}
	restrictToOwner(fc, remotePath)
	var done int64
	buf := make([]byte, 64*1024)
	for {
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				_ = out.Close()
				return werr
			}
			done += int64(n)
			progress.Emit(prog, progress.Event{
				Stage:      "Uploading",
				BytesDone:  done,
				BytesTotal: st.Size(),
				Label:      label,
			})
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = out.Close()
			return rerr
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	rst, err := fc.Stat(remotePath)
	if err != nil {
		return err
	}
	if rst.Size() != st.Size() {
		return fmt.Errorf("remote size mismatch (%d != %d)", rst.Size(), st.Size())
	}
	return nil
}

// Download fetches remoteName into cacheDir, decrypts if needed, verifies SHA-256 checksums,
// and returns the verified local .tar.zst path.
func (c *Client) Download(ctx context.Context, remoteName, cacheDir string, prog progress.Func) (string, error) {
	if err := ValidateName(remoteName); err != nil {
		return "", err
	}
	if cacheDir == "" {
		cacheDir = os.TempDir()
	}
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return "", err
	}
	sc, fc, _, err := c.dial(ctx)
	if err != nil {
		return "", err
	}
	defer sc.Close()
	defer fc.Close()

	remotePath := path.Join(c.cfg.RemoteDir, remoteName)
	rst, err := fc.Stat(remotePath)
	if err != nil {
		return "", fmt.Errorf("stat remote %s: %w", remoteName, err)
	}
	rf, err := fc.Open(remotePath)
	if err != nil {
		return "", fmt.Errorf("open remote %s: %w", remoteName, err)
	}
	defer rf.Close()

	dlPartial := filepath.Join(cacheDir, remoteName+".partial")
	out, err := os.OpenFile(dlPartial, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	var done int64
	buf := make([]byte, 64*1024)
	for {
		n, rerr := rf.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				_ = out.Close()
				_ = os.Remove(dlPartial)
				return "", werr
			}
			done += int64(n)
			progress.Emit(prog, progress.Event{
				Stage:      "Downloading",
				BytesDone:  done,
				BytesTotal: rst.Size(),
				Label:      remoteName,
			})
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = out.Close()
			_ = os.Remove(dlPartial)
			return "", rerr
		}
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dlPartial)
		return "", err
	}

	return FinishDownload(dlPartial, cacheDir, remoteName, c.secrets.ArchivePassphrase, prog)
}

// FinishDownload turns a downloaded file into a usable local archive: it decrypts it if name says so,
// checks every checksum, and moves it into cacheDir with its manifest. partial is always consumed.
func FinishDownload(partial, cacheDir, name, passphrase string, prog progress.Func) (string, error) {
	plainName := strings.TrimSuffix(name, EncryptedExt)
	finalLocal := filepath.Join(cacheDir, plainName)
	if strings.HasSuffix(name, EncryptedExt) {
		progress.Emit(prog, progress.Event{Stage: "Decrypting", Label: plainName})
		decTmp := finalLocal + ".dec.partial"
		err := DecryptFile(partial, decTmp, passphrase)
		_ = os.Remove(partial)
		if err != nil {
			_ = os.Remove(decTmp)
			return "", err
		}
		partial = decTmp
	}

	if _, err := archive.VerifyWithProgress(partial, prog); err != nil {
		_ = os.Remove(partial)
		return "", fmt.Errorf("downloaded archive failed verification: %w", err)
	}
	if err := os.Rename(partial, finalLocal); err != nil {
		_ = os.Remove(partial)
		return "", err
	}
	if m, err := archive.ReadManifest(finalLocal); err == nil {
		if b, jerr := json.MarshalIndent(m, "", "  "); jerr == nil {
			_ = os.WriteFile(archive.SidecarPath(finalLocal), b, 0o600)
		}
	}
	return finalLocal, nil
}

// Delete removes remoteName and its sidecar from RemoteDir.
func (c *Client) Delete(ctx context.Context, remoteName string) error {
	if err := ValidateName(remoteName); err != nil {
		return err
	}
	sc, fc, _, err := c.dial(ctx)
	if err != nil {
		return err
	}
	defer sc.Close()
	defer fc.Close()

	if err := fc.Remove(path.Join(c.cfg.RemoteDir, remoteName)); err != nil {
		return err
	}
	baseName := strings.TrimSuffix(remoteName, EncryptedExt)
	_ = fc.Remove(path.Join(c.cfg.RemoteDir, archive.SidecarPath(baseName)))
	return nil
}

// enforceRetention removes old archives beyond keep, but only ones whose sessions all have an
// equal-or-newer copy in a surviving archive. Count-only pruning deleted the other OS's sessions.
func (c *Client) enforceRetention(fc *sftp.Client) {
	remoteDir, keep := c.cfg.RemoteDir, c.cfg.KeepLast
	entries, err := fc.ReadDir(remoteDir)
	if err != nil {
		return
	}
	sidecars := map[string]os.FileInfo{}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".manifest.json") {
			sidecars[e.Name()] = e
		}
	}
	var archs []RetainItem
	for _, e := range entries {
		if e.IsDir() || !(strings.HasSuffix(e.Name(), archive.Ext) || strings.HasSuffix(e.Name(), archive.Ext+EncryptedExt)) {
			continue
		}
		it := RetainItem{Name: e.Name(), Time: e.ModTime()}
		sc := archive.SidecarPath(strings.TrimSuffix(e.Name(), EncryptedExt))
		if info, ok := sidecars[sc]; ok {
			it.Manifest, _ = c.fetchCachedSidecar(fc, path.Join(remoteDir, sc), "", sc, info)
		}
		archs = append(archs, it)
	}
	for _, name := range Prunable(archs, keep) {
		_ = fc.Remove(path.Join(remoteDir, name))
		_ = fc.Remove(path.Join(remoteDir, archive.SidecarPath(strings.TrimSuffix(name, EncryptedExt))))
	}
}

// RetainItem is one stored archive, as retention sees it.
type RetainItem struct {
	Name     string
	Time     time.Time
	Manifest *archive.Manifest // nil: contents unknown, never pruned
}

// Prunable returns archives beyond the newest keep whose every session is covered by a surviving archive.
func Prunable(archs []RetainItem, keep int) []string {
	if keep <= 0 || len(archs) <= keep {
		return nil
	}
	sort.Slice(archs, func(i, j int) bool { return archs[i].Time.After(archs[j].Time) })
	best := map[string]time.Time{} // newest Updated per session key among survivors
	survive := func(m *archive.Manifest) {
		for _, se := range m.Sessions {
			if se.HasChat() && se.Updated.After(best[se.Key]) {
				best[se.Key] = se.Updated
			}
		}
	}
	var out []string
	for i, a := range archs {
		if a.Manifest == nil {
			continue
		}
		covered := i >= keep
		for _, se := range a.Manifest.Sessions {
			if b, ok := best[se.Key]; covered && len(se.Files) > 0 && (!ok || b.Before(se.Updated)) {
				covered = false
			}
		}
		if covered {
			out = append(out, a.Name)
		} else {
			survive(a.Manifest)
		}
	}
	return out
}

type hostKey struct{ Type, Fingerprint string }

func readHostKeys(knownHostsPath, host string) ([]hostKey, error) {
	if knownHostsPath == "" {
		return nil, nil
	}
	b, err := os.ReadFile(knownHostsPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot check the server's identity: %w", err)
	}
	var out []hostKey
	for _, line := range strings.Split(string(b), "\n") {
		if f := strings.Fields(line); len(f) >= 3 && f[0] == host {
			out = append(out, hostKey{f[1], f[2]})
		}
	}
	return out, nil
}

func hostKeyAlgorithms(known []hostKey) []string {
	if len(known) == 0 {
		return nil
	}
	var first, rest []string
	for _, algo := range append(ssh.SupportedAlgorithms().HostKeys, ssh.KeyAlgoRSA) {
		keyType := algo
		if algo == ssh.KeyAlgoRSASHA256 || algo == ssh.KeyAlgoRSASHA512 {
			keyType = ssh.KeyAlgoRSA
		}
		if slices.ContainsFunc(known, func(k hostKey) bool { return k.Type == keyType }) {
			first = append(first, algo)
		} else {
			rest = append(rest, algo)
		}
	}
	return append(first, rest...)
}

func verifyOrRecordHostKey(knownHostsPath, host string, key ssh.PublicKey) error {
	if knownHostsPath == "" {
		return nil
	}
	sum := sha256.Sum256(key.Marshal())
	got := hostKey{key.Type(), base64.StdEncoding.EncodeToString(sum[:])}
	known, err := readHostKeys(knownHostsPath, host)
	if err != nil {
		return err
	}
	if slices.Contains(known, got) {
		return nil
	}
	if len(known) > 0 {
		return fmt.Errorf("SSH host key changed for %s (stored %s %s, got %s %s); remove its line from %s if the server was rebuilt",
			host, known[0].Type, known[0].Fingerprint, got.Type, got.Fingerprint, knownHostsPath)
	}
	if err := os.MkdirAll(filepath.Dir(knownHostsPath), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(knownHostsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = fmt.Fprintf(out, "%s %s %s\n", host, got.Type, got.Fingerprint)
	return err
}

// ReadPathMap fetches the shared Windows<->Linux PathMap from RemoteDir, returning a nil map if absent.
// stale reports a plain copy left by an older version while encryption is on: the caller writes it back.
func (c *Client) ReadPathMap(ctx context.Context) (m pathmap.Map, stale bool, err error) {
	sc, fc, _, err := c.dial(ctx)
	if err != nil {
		return nil, false, err
	}
	defer sc.Close()
	defer fc.Close()

	remotePath := path.Join(c.cfg.RemoteDir, SharedPathMapName)
	rf, err := fc.Open(remotePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("open remote %s: %w", SharedPathMapName, err)
	}
	defer rf.Close()

	b, err := io.ReadAll(io.LimitReader(rf, 1<<20))
	if err != nil {
		return nil, false, fmt.Errorf("read remote %s: %w", SharedPathMapName, err)
	}
	if strings.TrimSpace(string(b)) == "" {
		return nil, false, nil
	}
	stale = c.cfg.Encrypt
	if IsEncrypted(b) {
		if b, err = DecryptBytes(b, c.secrets.ArchivePassphrase); err != nil {
			return nil, false, fmt.Errorf("read remote %s: %w", SharedPathMapName, err)
		}
		stale = false
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, false, fmt.Errorf("parse remote %s: %w", SharedPathMapName, err)
	}
	return m, stale, nil
}

// WritePathMap writes the shared Windows<->Linux PathMap atomically to RemoteDir, encrypted when
// uploads are: folder names say as much about a person as chat titles do.
func (c *Client) WritePathMap(ctx context.Context, m pathmap.Map) error {
	if m == nil {
		m = pathmap.Map{}
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if c.cfg.Encrypt {
		if data, err = EncryptBytes(data, c.secrets.ArchivePassphrase); err != nil {
			return err
		}
	}

	sc, fc, _, err := c.dial(ctx)
	if err != nil {
		return err
	}
	defer sc.Close()
	defer fc.Close()

	if err := ensureRemoteDir(fc, c.cfg.RemoteDir); err != nil {
		return fmt.Errorf("create remote dir: %w", err)
	}
	remotePath := path.Join(c.cfg.RemoteDir, SharedPathMapName)
	partial := remotePath + ".partial"
	f, err := fc.Create(partial)
	if err != nil {
		return fmt.Errorf("create remote %s: %w", SharedPathMapName, err)
	}
	restrictToOwner(fc, partial)
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = fc.Remove(partial)
		return err
	}
	if err := f.Close(); err != nil {
		_ = fc.Remove(partial)
		return err
	}
	if err := replaceRemote(fc, partial, remotePath); err != nil {
		_ = fc.Remove(partial)
		return fmt.Errorf("finalize remote %s: %w", SharedPathMapName, err)
	}
	return nil
}

// ValidateName refuses names that could leave the folder they are used in.
func ValidateName(name string) error {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") || path.Base(name) != name || filepath.Base(name) != name {
		return fmt.Errorf("invalid remote file name %q", name)
	}
	return nil
}

func validateRemoteDir(dir string) (string, error) {
	d := strings.TrimSpace(dir)
	if d == "" {
		return "", errors.New("remote folder path is required")
	}
	if strings.ContainsAny(d, "\\\x00\n\r") {
		return "", fmt.Errorf("invalid remote folder path %q", dir)
	}
	if !strings.HasPrefix(d, "/") {
		return "", fmt.Errorf("remote folder path must start with '/': %q", dir)
	}
	// Before Clean, which resolves ".." away and would turn /a/../b into /b.
	for _, seg := range strings.Split(d, "/") {
		if seg == ".." {
			return "", fmt.Errorf("invalid remote folder path %q", dir)
		}
	}
	clean := path.Clean(d)
	if clean == "/" || clean == "." {
		return "", fmt.Errorf("refusing root path %q for backup folder", dir)
	}
	return clean, nil
}

// RenameDir renames the configured RemoteDir on the SFTP server to newDir,
// or creates newDir if RemoteDir does not exist yet. Refuses if newDir already exists.
func (c *Client) RenameDir(ctx context.Context, newDir string) (string, error) {
	target, err := validateRemoteDir(newDir)
	if err != nil {
		return "", err
	}
	oldDir := path.Clean(strings.TrimSpace(c.cfg.RemoteDir))
	if oldDir == target {
		return target, nil
	}

	sc, fc, _, err := c.dial(ctx)
	if err != nil {
		return "", err
	}
	defer sc.Close()
	defer fc.Close()

	if _, err := fc.Stat(target); err == nil {
		return "", fmt.Errorf("target folder %s already exists on the server; save it in the server settings or choose another name", target)
	}

	if oldDir != "" && oldDir != "/" && oldDir != "." {
		if st, err := fc.Stat(oldDir); err == nil && st.IsDir() {
			if err := fc.MkdirAll(path.Dir(target)); err != nil {
				return "", fmt.Errorf("create parent dir %s: %w", path.Dir(target), err)
			}
			if err := fc.Rename(oldDir, target); err != nil {
				return "", fmt.Errorf("rename %s to %s: %w", oldDir, target, err)
			}
			return target, nil
		}
	}

	if err := fc.MkdirAll(target); err != nil {
		return "", fmt.Errorf("create remote folder %s: %w", target, err)
	}
	_ = fc.Chmod(target, 0o700)
	return target, nil
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") || p == "~" {
		home, _ := os.UserHomeDir()
		if p == "~" {
			return home
		}
		return filepath.Join(home, p[2:])
	}
	return p
}
