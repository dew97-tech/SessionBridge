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

	// Trailing unauthenticated byte after final chunk must be rejected and clean up partial output.
	f, err := os.OpenFile(enc, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte{0x42})
	_ = f.Close()
	decTrailing := filepath.Join(dir, "trailing.tar.zst")
	if err := DecryptFile(enc, decTrailing, "super-secret-pass"); err == nil {
		t.Fatal("expected trailing byte after final chunk to be rejected")
	}
	if _, err := os.Stat(decTrailing); !os.IsNotExist(err) {
		t.Fatalf("expected failed decryption output to be removed")
	}
}

func TestEncryptDecryptAtChunkBoundaries(t *testing.T) {
	for _, size := range []int{0, 1, encChunkSize - 1, encChunkSize, encChunkSize + 1, 2 * encChunkSize} {
		payload := bytes.Repeat([]byte{7}, size)
		var enc, dec bytes.Buffer
		if err := encryptStream(bytes.NewReader(payload), &enc, "pass"); err != nil {
			t.Fatal(err)
		}
		if err := decryptStream(&enc, &dec, "pass"); err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		if !bytes.Equal(dec.Bytes(), payload) {
			t.Fatalf("size %d: content differs", size)
		}
	}
}
