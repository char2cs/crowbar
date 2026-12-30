package keep

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

const (
	fileMode   = 0o600
	outputName = "output"
	logName    = "log"
)

type cabinet struct {
	directory string
	limit     int64
}

func (c *cabinet) Open(
	owner extension.ID,
	key string,
) (
	kept Kept,
	err error,
) {
	folder := c.folder(owner, key)
	if err = os.MkdirAll(folder, directoryMode); err != nil {
		return nil, fmt.Errorf("keep: create %s: %w", folder, err)
	}
	output, err := c.create(filepath.Join(folder, outputName))
	if err != nil {
		return nil, err
	}
	log, err := c.create(filepath.Join(folder, logName))
	if err != nil {
		return nil, errors.Join(err, output.close())
	}
	return &pair{output: output, log: log}, nil
}

func (c *cabinet) Read(
	owner extension.ID,
	key string,
	which work.Which,
	offset int64,
	length int,
) (
	data []byte,
	total int64,
	err error,
) {
	name, err := nameOf(which)
	if err != nil {
		return nil, 0, err
	}
	file, err := os.Open(filepath.Clean(filepath.Join(c.folder(owner, key), name)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, fault.NotFound{What: "nothing is kept for " + key}
	}
	if err != nil {
		return nil, 0, fmt.Errorf("keep: open: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return slice(file, offset, length)
}

func (c *cabinet) Forget(
	owner extension.ID,
	key string,
) (
	err error,
) {
	if err = os.RemoveAll(c.folder(owner, key)); err != nil {
		return fmt.Errorf("keep: forget: %w", err)
	}
	return nil
}

func (c *cabinet) folder(
	owner extension.ID,
	key string,
) (
	folder string,
) {
	sum := sha256.Sum256([]byte(string(owner) + "\x00" + key))
	return filepath.Join(c.directory, hex.EncodeToString(sum[:]))
}

func (c *cabinet) create(
	path string,
) (
	created *capped,
	err error,
) {
	file, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fileMode)
	if err != nil {
		return nil, fmt.Errorf("keep: create: %w", err)
	}
	return &capped{file: file, limit: c.limit}, nil
}

func nameOf(
	which work.Which,
) (
	name string,
	err error,
) {
	switch which {
	case work.Output:
		return outputName, nil
	case work.Log:
		return logName, nil
	default:
		return "", fault.Invalid{Reason: "neither output nor log"}
	}
}

func slice(
	file *os.File,
	offset int64,
	length int,
) (
	data []byte,
	total int64,
	err error,
) {
	info, err := file.Stat()
	if err != nil {
		return nil, 0, fmt.Errorf("keep: size: %w", err)
	}
	total = info.Size()
	if offset < 0 || length < 0 {
		return nil, total, fault.Invalid{Reason: "negative offset or length"}
	}
	data = make([]byte, max(0, min(int64(length), total-offset)))
	if _, err = file.ReadAt(data, offset); err != nil && !errors.Is(err, io.EOF) {
		return nil, total, fmt.Errorf("keep: read: %w", err)
	}
	return data, total, nil
}
