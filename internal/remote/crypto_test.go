package remote

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "plain.tar.zst")
	enc := filepath.Join(dir, "plain.tar.zst.enc")
	dec := filepath.Join(dir, "restored.tar.zst")

	// Multi-chunk payload (> 64 KB) to exercise chunk counter & final flag.
	payload := make([]byte, 150*1024+123)
	if _, err := rand.Read(payload); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, payload, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := EncryptFile(src, enc, "super-secret-pass"); err != nil {
		t.Fatal(err)
	}
	if err := DecryptFile(enc, dec, "wrong-pass"); err == nil {
		t.Fatal("expected wrong passphrase to fail")
	}
	if err := DecryptFile(enc, dec, "super-secret-pass"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dec)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatal("decrypted bytes do not match original")
	}
}
