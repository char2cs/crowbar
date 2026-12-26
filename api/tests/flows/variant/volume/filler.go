package volume

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

const (
	fillerDir   = ".disk-filler"
	largeChunk  = 1 << 20
	smallChunk  = 4 << 10
	blocksName  = "blocks"
	emptyFormat = "empty-%d"
)

type Filler interface {
	Fill() error
	Free() error
}

type CreateFunc func(name string) (io.WriteCloser, error)

type filler struct {
	dir    string
	create CreateFunc
}

func NewFiller(
	dir string,
	create CreateFunc,
) Filler {
	return filler{dir: filepath.Join(dir, fillerDir), create: create}
}

func CreateFile(
	name string,
) (
	io.WriteCloser,
	error,
) {
	return os.Create(filepath.Clean(name))
}

func (f filler) Fill() error {
	if err := os.MkdirAll(f.dir, dirMode); err != nil {
		return fmt.Errorf("fill volume: %w", err)
	}
	if err := f.fillBlocks(); err != nil {
		return fmt.Errorf("fill volume blocks: %w", err)
	}
	if err := f.fillEntries(); err != nil {
		return fmt.Errorf("fill volume entries: %w", err)
	}
	return nil
}

func (f filler) Free() error {
	if err := os.RemoveAll(f.dir); err != nil {
		return fmt.Errorf("free volume: %w", err)
	}
	return nil
}

func (f filler) fillBlocks() (
	err error,
) {
	file, err := f.create(filepath.Join(f.dir, blocksName))
	if err != nil {
		return ignoreFull(err)
	}
	defer func() { err = errors.Join(err, ignoreFull(file.Close())) }()
	for _, size := range []int{largeChunk, smallChunk} {
		if err = writeUntilFull(file, make([]byte, size)); err != nil {
			return err
		}
	}
	return nil
}

func (f filler) fillEntries() error {
	for index := 0; ; index++ {
		file, err := f.create(filepath.Join(f.dir, fmt.Sprintf(emptyFormat, index)))
		if err != nil {
			return ignoreFull(err)
		}
		if err = file.Close(); err != nil {
			return ignoreFull(err)
		}
	}
}

func writeUntilFull(
	to io.Writer,
	chunk []byte,
) error {
	for {
		if _, err := to.Write(chunk); err != nil {
			return ignoreFull(err)
		}
	}
}

func ignoreFull(
	err error,
) error {
	if errors.Is(err, syscall.ENOSPC) {
		return nil
	}
	return err
}
