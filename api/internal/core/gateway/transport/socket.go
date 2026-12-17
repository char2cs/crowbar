package transport

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
)

const (
	privateDirMode      = 0o700
	privateSocketMode   = 0o600
	groupOtherWriteBits = 0o022
)

var ErrDaemonRunning = errors.New("gateway: socket: daemon already running")

func NewSocket(
	host string,
) (
	net.Listener,
	error,
) {
	return listenSocket(host, os.Chmod)
}

func listenSocket(
	host string,
	chmod func(string, os.FileMode) error,
) (
	net.Listener,
	error,
) {
	path, err := SocketPath(host)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(path), privateDirMode); err != nil {
		return nil, fmt.Errorf("gateway: socket: create dir for %s: %w", path, err)
	}
	if err := privateDir(filepath.Dir(path)); err != nil {
		return nil, err
	}

	if err := handleStale(path); err != nil {
		return nil, err
	}

	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", path)
	if err != nil {
		return nil, fmt.Errorf("gateway: socket: listen %s: %w", path, err)
	}

	if runtime.GOOS != "windows" {
		if err := chmod(path, privateSocketMode); err != nil {
			return nil, errors.Join(fmt.Errorf("gateway: socket: chmod %s: %w", path, err), ln.Close())
		}
	}

	return &socketListener{Listener: ln, path: path}, nil
}

func privateDir(
	dir string,
) error {
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("gateway: socket: %w", err)
	}
	if foreignOwner(info) {
		return fmt.Errorf("gateway: socket: %s belongs to another user", dir)
	}
	if info.Mode()&os.ModeSticky == 0 && info.Mode().Perm()&groupOtherWriteBits != 0 {
		return fmt.Errorf("gateway: socket: others can write to %s; make it owner-only (chmod 700)", dir)
	}
	return nil
}

func handleStale(
	path string,
) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}

	conn, err := (&net.Dialer{}).DialContext(context.Background(), "unix", path)
	if err != nil {
		return os.Remove(path)
	}

	if closeErr := conn.Close(); closeErr != nil {
		return errors.Join(ErrDaemonRunning, closeErr)
	}
	return ErrDaemonRunning
}

func foreignOwner(
	info os.FileInfo,
) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	owned := st.Uid == 0 || int(st.Uid) == os.Getuid()
	return !owned
}
