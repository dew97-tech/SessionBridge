package remote

import (
	"context"

	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/progress"
)

// Store is a place outside this computer that keeps backups: a server over SFTP (Client) or Google
// Drive (internal/gdrive). Archives are addressed by the names List returns.
type Store interface {
	// TestConnection signs in and reports whether backups can be written.
	TestConnection(ctx context.Context) (*TestResult, error)
	// List returns the stored archives, newest first. cacheDir keeps manifests between calls.
	List(ctx context.Context, cacheDir string) ([]RemoteArchive, error)
	// Upload stores a local archive and returns where it went; the last path element is its name.
	Upload(ctx context.Context, localArchivePath string, prog progress.Func) (string, error)
	// Download fetches, decrypts and verifies an archive and returns its path in cacheDir.
	Download(ctx context.Context, name, cacheDir string, prog progress.Func) (string, error)
	Delete(ctx context.Context, name string) error
	// ReadPathMap returns a nil map when there is none. stale asks the caller to write it again.
	ReadPathMap(ctx context.Context) (m pathmap.Map, stale bool, err error)
	WritePathMap(ctx context.Context, m pathmap.Map) error
}

var _ Store = (*Client)(nil)
