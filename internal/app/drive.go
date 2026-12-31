package app

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"sessionbridge/internal/config"
	"sessionbridge/internal/gdrive"
	"sessionbridge/internal/googleauth"
)

// MinDrivePassphrase is the shortest backup passphrase Google Drive is used with. Whoever gets into
// the Google account can try passphrases for as long as they like.
const MinDrivePassphrase = 12

var (
	errDriveNotConnected = errors.New("Google Drive is not connected")
	errWrongPassphrase   = errors.New("wrong passphrase: it opens none of the backups in this folder")
	errDrivePassphrase   = fmt.Errorf("Google Drive needs a backup passphrase of at least %d characters", MinDrivePassphrase)
)

// DriveStatus is what this computer knows about Google Drive without asking Google.
type DriveStatus struct {
	Available   bool   `json:"available"` // this build can sign in to Google
	Unavailable string `json:"unavailable,omitempty"`
	Connected   bool   `json:"connected"`
	Email       string `json:"email,omitempty"`
	FolderID    string `json:"folder_id,omitempty"`
	FolderName  string `json:"folder_name,omitempty"`
	Active      bool   `json:"active"`        // backups go there
	TokenInFile bool   `json:"token_in_file"` // no keyring here, so the sign-in is in secrets.json
}

// DriveFolderInfo describes the folder that was just chosen.
type DriveFolderInfo struct {
	Folder  gdrive.Folder `json:"folder"`
	Backups int           `json:"backups"`
	Locked  int           `json:"locked"` // backups the saved passphrase does not open
}

// DriveStatus reports the state of the Google Drive connection.
func (s *Service) DriveStatus() DriveStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r := s.cfg.Remote
	st := DriveStatus{
		Connected: r.Drive.AccountID != "", Email: r.Drive.AccountEmail,
		FolderID: r.Drive.FolderID, FolderName: r.Drive.FolderName,
		Active:      r.IsDrive() && r.Enabled && r.Configured(),
		TokenInFile: s.secrets.DriveRefreshToken != "",
	}
	if _, err := googleauth.LoadClient(filepath.Dir(s.cfgPath)); err != nil {
		st.Unavailable = err.Error()
	} else {
		st.Available = true
	}
	return st
}

// ConnectDrive signs in to Google. show receives the Google page to open. Starting again replaces a
// sign-in that is still waiting, for example because its browser tab was closed.
func (s *Service) ConnectDrive(ctx context.Context, show func(page string)) (*DriveStatus, error) {
	client, err := googleauth.LoadClient(filepath.Dir(s.cfgPath))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.driveMu.Lock()
	if s.driveWaiting != nil {
		s.driveWaiting()
	}
	s.driveWaiting = cancel
	s.driveMu.Unlock()

	src, err := client.Connect(ctx, show)
	if err != nil {
		return nil, err
	}
	acc, err := gdrive.New(src, gdrive.Options{}).Account(ctx)
	if err != nil {
		return nil, err
	}

	cfg := s.Config()
	d := &cfg.Remote.Drive
	if d.AccountID != "" && d.AccountID != acc.ID {
		// The unused token is dropped, not revoked: revoking would sign out that account everywhere.
		return nil, fmt.Errorf("you signed in as %s, but this computer uses %s: disconnect first to change the account", acc.Email, d.AccountEmail)
	}
	if err := s.saveDriveToken(acc.ID, src.RefreshToken()); err != nil {
		return nil, err
	}
	d.AccountID, d.AccountEmail = acc.ID, acc.Email
	if err := s.SaveConfig(cfg); err != nil {
		return nil, err
	}
	s.driveMu.Lock()
	s.driveSource, s.driveAccount = src, acc.ID
	s.driveMu.Unlock()
	s.setDriveReported("")
	st := s.DriveStatus()
	return &st, nil
}

// saveDriveToken prefers the system keyring. Without one the token goes into secrets.json, which only
// this user can read, and DriveStatus says so.
func (s *Service) saveDriveToken(accountID, token string) error {
	inFile := ""
	if err := googleauth.SaveToKeyring(accountID, token); err != nil {
		inFile = token
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.secrets.DriveRefreshToken == inFile {
		return nil
	}
	sec := s.secrets
	sec.DriveRefreshToken = inFile
	if err := config.SaveSecrets(config.SecretsPath(s.cfgPath), sec); err != nil {
		return err
	}
	s.secrets = sec
	return nil
}

func (s *Service) driveToken(accountID string) (string, error) {
	s.mu.RLock()
	inFile := s.secrets.DriveRefreshToken
	s.mu.RUnlock()
	if inFile != "" {
		return inFile, nil
	}
	tok, err := googleauth.LoadFromKeyring(accountID)
	if errors.Is(err, googleauth.ErrNotSaved) {
		return "", googleauth.ErrReconnect
	}
	if err != nil {
		return "", fmt.Errorf("read the Google sign-in: %w", err)
	}
	return tok, nil
}

// driveClient signs in with the saved account. The access token is shared between calls.
func (s *Service) driveClient(opt gdrive.Options) (*gdrive.Client, error) {
	id := s.Config().Remote.Drive.AccountID
	if id == "" {
		return nil, errDriveNotConnected
	}
	s.driveMu.Lock()
	defer s.driveMu.Unlock()
	if s.driveSource == nil || s.driveAccount != id {
		client, err := googleauth.LoadClient(filepath.Dir(s.cfgPath))
		if err != nil {
			return nil, err
		}
		tok, err := s.driveToken(id)
		if err != nil {
			return nil, err
		}
		s.driveSource, s.driveAccount = client.NewSource(tok), id
	}
	return gdrive.New(s.driveSource, opt), nil
}

func (s *Service) archivePassphrase() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.secrets.ArchivePassphrase
}

// driveStore is the Google Drive side of remoteClient.
func (s *Service) driveStore(r config.RemoteConfig, pass string) (*gdrive.Client, error) {
	if !r.Configured() {
		return nil, errors.New("no Google Drive folder is chosen for backups")
	}
	if utf8.RuneCountInString(pass) < MinDrivePassphrase {
		return nil, errDrivePassphrase
	}
	return s.driveClient(gdrive.Options{
		FolderID: r.Drive.FolderID, FolderName: r.Drive.FolderName,
		Passphrase: pass, KeepLast: r.KeepLast, CacheDir: s.remoteCacheDir(),
	})
}

// DriveFolders lists the backup folders in the connected Drive.
func (s *Service) DriveFolders(ctx context.Context) ([]gdrive.Folder, error) {
	c, err := s.driveClient(gdrive.Options{})
	if err != nil {
		return nil, err
	}
	return c.Folders(ctx)
}

// CreateDriveFolder makes a backup folder. UseDriveFolder then selects it.
func (s *Service) CreateDriveFolder(ctx context.Context, name string) (*gdrive.Folder, error) {
	c, err := s.driveClient(gdrive.Options{})
	if err != nil {
		return nil, err
	}
	return c.CreateFolder(ctx, name)
}

// UseDriveFolder makes a Drive folder the place for backups, restores and sync. newPass replaces the
// saved passphrase, unless it is nil. Nothing is saved when the passphrase opens none of the backups
// already there, because new ones would then be unreadable for the user's other computers.
func (s *Service) UseDriveFolder(ctx context.Context, id string, newPass *string) (*DriveFolderInfo, error) {
	pass := s.archivePassphrase()
	if newPass != nil {
		pass = *newPass
	}
	c, err := s.driveClient(gdrive.Options{})
	if err != nil {
		return nil, err
	}
	f, err := c.OpenFolder(ctx, id)
	if err != nil {
		return nil, err
	}
	cfg := s.Config()
	cfg.Remote.Protocol, cfg.Remote.Enabled = config.ProtocolDrive, true
	cfg.Remote.Drive.FolderID, cfg.Remote.Drive.FolderName = f.ID, f.Name
	store, err := s.driveStore(cfg.Remote, pass)
	if err != nil {
		return nil, err
	}
	list, err := store.List(ctx, "") // without the cache, which holds what an earlier passphrase opened
	if err != nil {
		return nil, err
	}
	info := &DriveFolderInfo{Folder: *f, Backups: len(list)}
	for _, a := range list {
		if a.Locked {
			info.Locked++
		}
	}
	if info.Backups > 0 && info.Locked == info.Backups {
		return nil, errWrongPassphrase
	}
	if newPass != nil {
		if err := s.UpdateSecrets(nil, nil, newPass); err != nil {
			return nil, err
		}
	}
	if err := s.SaveConfig(cfg); err != nil {
		return nil, err
	}
	return info, nil
}

// DisconnectDrive forgets the sign-in on this computer. everywhere also ends it at Google, for all of
// the user's computers. Backups in Drive stay.
func (s *Service) DisconnectDrive(ctx context.Context, everywhere bool) error {
	cfg := s.Config()
	id := cfg.Remote.Drive.AccountID
	if id == "" {
		return errDriveNotConnected
	}
	if everywhere {
		tok, err := s.driveToken(id)
		if err == nil {
			err = googleauth.Revoke(ctx, tok)
		}
		if err != nil && !errors.Is(err, googleauth.ErrReconnect) {
			return err // keep the token, so the user can try again
		}
	}
	s.mu.Lock()
	sec := s.secrets
	inFile := sec.DriveRefreshToken != ""
	sec.DriveRefreshToken = ""
	err := config.SaveSecrets(config.SecretsPath(s.cfgPath), sec)
	if err == nil {
		s.secrets = sec
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if err := googleauth.DeleteFromKeyring(id); err != nil && !inFile { // no keyring, nothing in it
		return fmt.Errorf("remove the Google sign-in from the system keyring: %w", err)
	}
	s.driveMu.Lock()
	s.driveSource, s.driveAccount = nil, ""
	s.driveMu.Unlock()
	cfg.Remote.Drive = config.DriveConfig{}
	if cfg.Remote.IsDrive() {
		cfg.Remote.Protocol, cfg.Remote.Enabled = config.ProtocolSFTP, false
	}
	return s.SaveConfig(cfg)
}

// GeneratePassphrase returns a passphrase nobody can guess, in groups that are easy to copy by hand.
func GeneratePassphrase() string {
	const letters = "abcdefghjkmnpqrstvwxyz0123456789" // 32, without look-alikes i, l, o, u
	var b [24]byte                                     // 120 bits
	_, _ = rand.Read(b[:])
	var out strings.Builder
	for i, v := range b {
		if i > 0 && i%4 == 0 {
			out.WriteByte('-')
		}
		out.WriteByte(letters[v&31])
	}
	return out.String()
}

// TransferTimeout bounds one backup, restore download or sync. Drive transfers notice a dead
// connection themselves, so a large first backup over a slow line gets the time it needs.
func (s *Service) TransferTimeout() time.Duration {
	if s.Config().Remote.IsDrive() {
		return 5 * time.Hour
	}
	return 20 * time.Minute
}

// StatusTimeout bounds one look at the stored backups.
func (s *Service) StatusTimeout() time.Duration {
	if s.Config().Remote.IsDrive() {
		return 90 * time.Second
	}
	return 25 * time.Second
}

func (s *Service) setDriveReported(problem string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.DriveReported != problem {
		s.state.DriveReported = problem
		_ = config.SaveState(config.StatePath(s.cfgPath), s.state)
	}
}

// Notice is a short message for a desktop notification.
type Notice struct{ Title, Body string }

// DriveNotice decides what automatic sync tells the user about its result err: only problems the user
// has to solve, and each of them once, not every half hour. A run without an error starts over.
func (s *Service) DriveNotice(err error) *Notice {
	var problem string
	var n Notice
	switch {
	case err == nil:
		s.setDriveReported("")
		return nil
	case errors.Is(err, googleauth.ErrReconnect):
		problem = "sign-in"
		n = Notice{"Google Drive needs you to sign in again", "Automatic sync is paused. Open SessionBridge and connect Google Drive again."}
	case errors.Is(err, googleauth.ErrKeyring):
		problem = "keyring"
		n = Notice{"SessionBridge can’t open the system keyring", "Automatic sync is paused, because the Google sign-in is kept there. Unlock the keyring to go on."}
	default:
		return nil
	}
	if s.State().DriveReported == problem {
		return nil
	}
	s.setDriveReported(problem)
	return &n
}
