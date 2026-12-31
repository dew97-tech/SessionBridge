// Package remote implements encrypted and plain archive sync with a HostTier KVM VPC over SFTP.
package remote

import (
	"bytes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

const (
	encMagic     = "SBENC1\x00\x01"
	encSaltLen   = 32
	encNonceLen  = chacha20poly1305.NonceSize // 12 bytes
	encChunkSize = 64 * 1024
)

// EncryptFile encrypts srcPath into dstPath using Argon2id + chunked ChaCha20-Poly1305.
func EncryptFile(srcPath, dstPath, passphrase string) error {
	if passphrase == "" {
		return errors.New("passphrase is required for encrypted upload")
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = out.Close()
			_ = os.Remove(dstPath)
		}
	}()

	if err := encryptStream(in, out, passphrase); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	ok = true
	return nil
}

func encryptStream(in io.Reader, out io.Writer, passphrase string) error {
	var salt [encSaltLen]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return err
	}
	var baseNonce [encNonceLen]byte
	if _, err := rand.Read(baseNonce[:]); err != nil {
		return err
	}
	key := argon2.IDKey([]byte(passphrase), salt[:], 2, 64*1024, 4, chacha20poly1305.KeySize)
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return err
	}
	if _, err := out.Write([]byte(encMagic)); err != nil {
		return err
	}
	if _, err := out.Write(salt[:]); err != nil {
		return err
	}
	if _, err := out.Write(baseNonce[:]); err != nil {
		return err
	}

	buf := make([]byte, encChunkSize)
	var counter uint64
	for {
		n, rerr := io.ReadFull(in, buf)
		if n > 0 {
			if err := writeChunk(out, aead, baseNonce[:], counter, buf[:n], rerr == io.EOF || rerr == io.ErrUnexpectedEOF); err != nil {
				return err
			}
			counter++
		}
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			if n == 0 {
				if err := writeChunk(out, aead, baseNonce[:], counter, nil, true); err != nil {
					return err
				}
			}
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
}

// DecryptFile decrypts srcPath (written by EncryptFile) into dstPath.
func DecryptFile(srcPath, dstPath, passphrase string) error {
	if passphrase == "" {
		return errors.New("passphrase is required to decrypt this archive")
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = out.Close()
			_ = os.Remove(dstPath)
		}
	}()

	if err := decryptStream(in, out, passphrase); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	ok = true
	return nil
}

func decryptStream(in io.Reader, out io.Writer, passphrase string) error {
	hdr := make([]byte, len(encMagic)+encSaltLen+encNonceLen)
	if _, err := io.ReadFull(in, hdr); err != nil {
		return fmt.Errorf("read encrypted header: %w", err)
	}
	if string(hdr[:len(encMagic)]) != encMagic {
		return errors.New("not a SessionBridge encrypted archive")
	}
	salt := hdr[len(encMagic) : len(encMagic)+encSaltLen]
	baseNonce := hdr[len(encMagic)+encSaltLen:]

	key := argon2.IDKey([]byte(passphrase), salt, 2, 64*1024, 4, chacha20poly1305.KeySize)
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return err
	}

	var counter uint64
	var lenBuf [5]byte // 4-byte ciphertext len + 1-byte final flag
	for {
		if _, err := io.ReadFull(in, lenBuf[:]); err != nil {
			return fmt.Errorf("truncated encrypted stream: %w", err)
		}
		ctLen := binary.BigEndian.Uint32(lenBuf[:4])
		finalFlag := lenBuf[4]
		if finalFlag != 0 && finalFlag != 1 {
			return errors.New("corrupt encrypted chunk flag")
		}
		if ctLen > uint32(encChunkSize+aead.Overhead()+1024) {
			return errors.New("corrupt encrypted chunk size")
		}
		ct := make([]byte, ctLen)
		if _, err := io.ReadFull(in, ct); err != nil {
			return fmt.Errorf("read encrypted chunk: %w", err)
		}
		nonce := chunkNonce(baseNonce, counter)
		aad := []byte{finalFlag}
		pt, err := aead.Open(nil, nonce, ct, aad)
		if err != nil {
			return errors.New("decryption failed: wrong passphrase or corrupted archive")
		}
		if len(pt) > 0 {
			if _, err := out.Write(pt); err != nil {
				return err
			}
		}
		counter++
		if finalFlag == 1 {
			var trailing [1]byte
			n, rerr := in.Read(trailing[:])
			if n > 0 || (rerr != nil && rerr != io.EOF) {
				return errors.New("unexpected trailing data after final encrypted chunk")
			}
			return nil
		}
	}
}

// EncryptBytes is EncryptFile for small data held in memory.
func EncryptBytes(plain []byte, passphrase string) ([]byte, error) {
	if passphrase == "" {
		return nil, errors.New("passphrase is required for encrypted upload")
	}
	var out bytes.Buffer
	if err := encryptStream(bytes.NewReader(plain), &out, passphrase); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// DecryptBytes opens data written by EncryptBytes or EncryptFile.
func DecryptBytes(data []byte, passphrase string) ([]byte, error) {
	var out bytes.Buffer
	if err := decryptStream(bytes.NewReader(data), &out, passphrase); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// IsEncrypted reports whether data starts like something EncryptBytes or EncryptFile wrote.
func IsEncrypted(data []byte) bool { return bytes.HasPrefix(data, []byte(encMagic)) }

func writeChunk(out io.Writer, aead cipher.AEAD, baseNonce []byte, counter uint64, pt []byte, final bool) error {
	flag := byte(0)
	if final {
		flag = 1
	}
	nonce := chunkNonce(baseNonce, counter)
	ct := aead.Seal(nil, nonce, pt, []byte{flag})
	var hdr [5]byte
	binary.BigEndian.PutUint32(hdr[:4], uint32(len(ct)))
	hdr[4] = flag
	if _, err := out.Write(hdr[:]); err != nil {
		return err
	}
	_, err := out.Write(ct)
	return err
}

func chunkNonce(base []byte, counter uint64) []byte {
	n := make([]byte, encNonceLen)
	copy(n, base)
	var c [8]byte
	binary.BigEndian.PutUint64(c[:], counter)
	for i := 0; i < 8; i++ {
		n[encNonceLen-8+i] ^= c[i]
	}
	return n
}
