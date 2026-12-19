package persist

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
)

const (
	dirMode      os.FileMode = 0o700
	bufferSuffix             = ".buf"
	tempInfix                = ".buf-*"
)

type tempFile interface {
	io.Writer
	Name() string
	Sync() error
	Close() error
}

type Buffer struct {
	dir        string
	createTemp func(string, string) (tempFile, error)
}

func NewBuffer(
	dir string,
) *Buffer {
	return &Buffer{
		dir:        dir,
		createTemp: osCreateTemp,
	}
}

func osCreateTemp(
	dir string,
	pattern string,
) (
	tempFile,
	error,
) {
	return os.CreateTemp(dir, pattern)
}

func (b *Buffer) Read(
	sessionID string,
) (
	[]byte,
	error,
) {
	data, err := os.ReadFile(b.path(sessionID))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

func (b *Buffer) Write(
	sessionID string,
	data []byte,
) error {
	if err := os.MkdirAll(b.dir, dirMode); err != nil {
		return fmt.Errorf("persistence: mkdir %s: %w", b.dir, err)
	}
	staged, err := b.stage(sessionID, data)
	if err != nil {
		return err
	}
	if err := os.Rename(staged, b.path(sessionID)); err != nil {
		return discard(staged, fmt.Errorf("persistence: rename: %w", err))
	}
	b.syncDir()
	return nil
}

func (b *Buffer) Delete(
	sessionID string,
) error {
	err := os.Remove(b.path(sessionID))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("persistence: delete %s: %w", sessionID, err)
	}
	return nil
}

func (b *Buffer) path(
	sessionID string,
) string {
	return filepath.Join(b.dir, sessionID+bufferSuffix)
}

func (b *Buffer) stage(
	sessionID string,
	data []byte,
) (
	string,
	error,
) {
	tmp, err := b.createTemp(b.dir, sessionID+tempInfix)
	if err != nil {
		return "", fmt.Errorf("persistence: create temp: %w", err)
	}
	name := tmp.Name()
	if err := fill(tmp, data); err != nil {
		return "", discard(name, err)
	}
	if err := tmp.Close(); err != nil {
		return "", discard(name, fmt.Errorf("persistence: close temp: %w", err))
	}
	return name, nil
}

func fill(
	tmp tempFile,
	data []byte,
) error {
	if _, err := tmp.Write(data); err != nil {
		return closeAfter(tmp, fmt.Errorf("persistence: write temp: %w", err))
	}
	if err := tmp.Sync(); err != nil {
		return closeAfter(tmp, fmt.Errorf("persistence: sync temp: %w", err))
	}
	return nil
}

func closeAfter(
	tmp tempFile,
	failure error,
) error {
	if err := tmp.Close(); err != nil {
		return errors.Join(failure, fmt.Errorf("persistence: close temp: %w", err))
	}
	return failure
}

func discard(
	name string,
	failure error,
) error {
	if err := os.Remove(name); err != nil {
		return errors.Join(failure, fmt.Errorf("persistence: remove temp: %w", err))
	}
	return failure
}

func (b *Buffer) syncDir() {
	d, err := os.Open(b.dir)
	if err != nil {
		slog.Warn("persistence: open dir to sync", "dir", b.dir, "err", err)
		return
	}
	if err := errors.Join(d.Sync(), d.Close()); err != nil {
		slog.Warn("persistence: sync dir", "dir", b.dir, "err", err)
	}
}
