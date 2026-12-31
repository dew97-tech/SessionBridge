package googleauth

import (
	"errors"
	"time"

	"github.com/zalando/go-keyring"
)

const keyringService = "SessionBridge Google Drive"

// keyringWait bounds a keyring that waits for an unlock prompt nobody sees.
const keyringWait = time.Minute

var (
	// ErrNotSaved means the keyring works but holds no sign-in for this account.
	ErrNotSaved       = errors.New("no saved Google sign-in on this computer")
	errKeyringNoReply = errors.New("the system keyring did not answer: unlock it and try again")
)

func withinWait[T any](fn func() (T, error)) (T, error) {
	type result struct {
		v   T
		err error
	}
	ch := make(chan result, 1)
	go func() {
		v, err := fn()
		ch <- result{v, err}
	}()
	select {
	case r := <-ch:
		return r.v, r.err
	case <-time.After(keyringWait):
		var zero T
		return zero, errKeyringNoReply
	}
}

// SaveToKeyring stores a refresh token under the Google account it belongs to.
func SaveToKeyring(accountID, refreshToken string) error {
	_, err := withinWait(func() (struct{}, error) {
		return struct{}{}, keyring.Set(keyringService, accountID, refreshToken)
	})
	return err
}

// LoadFromKeyring returns ErrNotSaved when the keyring has no token for the account.
func LoadFromKeyring(accountID string) (string, error) {
	tok, err := withinWait(func() (string, error) { return keyring.Get(keyringService, accountID) })
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotSaved
	}
	return tok, err
}

// DeleteFromKeyring forgets the token; having none is not an error.
func DeleteFromKeyring(accountID string) error {
	_, err := withinWait(func() (struct{}, error) {
		return struct{}{}, keyring.Delete(keyringService, accountID)
	})
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}
