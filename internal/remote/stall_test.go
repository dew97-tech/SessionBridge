package remote

import (
	"context"
	"io"
	"net"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"sessionbridge/internal/config"
	"sessionbridge/internal/sftptest"
)

func clientFor(t *testing.T, port int, dir string) *Client {
	t.Helper()
	c, err := NewClient(config.RemoteConfig{Host: "127.0.0.1", Port: port, User: "u", Auth: "password", RemoteDir: dir}, config.Secrets{RemotePassword: "pw"}, "")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func mustReturn(t *testing.T, within time.Duration, f func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- f() }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a silent server was reported as working")
		}
	case <-time.After(within):
		t.Fatalf("still blocked after %v", within)
	}
}

func TestSilentServerDoesNotHang(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			if _, err := ln.Accept(); err != nil { // accepts, never speaks
				return
			}
		}
	}()
	c := clientFor(t, ln.Addr().(*net.TCPAddr).Port, "/x")
	t.Run("caller's deadline", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		mustReturn(t, 5*time.Second, func() error { _, err := c.TestConnection(ctx); return err })
	})
	t.Run("own limit", func(t *testing.T) {
		defer func(d time.Duration) { setupTimeout = d }(setupTimeout)
		setupTimeout = 200 * time.Millisecond
		mustReturn(t, 5*time.Second, func() error { _, err := c.TestConnection(context.Background()); return err })
	})
}

// A server that goes silent after login is given up on too.
func TestConnectionLostMidway(t *testing.T) {
	defer func(d time.Duration) { stallTimeout = d }(stallTimeout)
	stallTimeout = time.Second
	root := t.TempDir()
	host, port := sftptest.Start(t, root, "u", "pw")
	var silent atomic.Bool
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			in, err := ln.Accept()
			if err != nil {
				return
			}
			out, err := net.Dial("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
			if err != nil {
				return
			}
			go func() { _, _ = io.Copy(out, in) }()
			go func() {
				buf := make([]byte, 32<<10)
				for {
					n, err := out.Read(buf)
					if err != nil {
						in.Close()
						return
					}
					if !silent.Load() {
						_, _ = in.Write(buf[:n])
					}
				}
			}()
		}
	}()
	c := clientFor(t, ln.Addr().(*net.TCPAddr).Port, root)
	sc, fc, _, err := c.dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	defer fc.Close()
	if _, err := fc.ReadDir(root); err != nil {
		t.Fatal(err)
	}
	silent.Store(true)
	mustReturn(t, 10*time.Second, func() error { _, err := fc.ReadDir(root); return err })
}
