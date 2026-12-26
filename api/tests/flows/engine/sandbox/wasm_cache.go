package sandbox

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

const (
	cacheDirName = "cache"
	wasmDirName  = "wasm"
	cacheMode    = 0o600
)

func (h Home) AdoptWasmCache(
	warm Home,
) error {
	source := filepath.Join(warm.Crowbar, cacheDirName, wasmDirName)
	target := filepath.Join(h.Crowbar, cacheDirName, wasmDirName)
	err := filepath.WalkDir(source, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		return adopt(path, target+path[len(source):], entry)
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("adopt the wasm cache: %w", err)
	}
	return nil
}

func adopt(
	source string,
	target string,
	entry fs.DirEntry,
) error {
	if entry.IsDir() {
		return os.MkdirAll(target, DirMode)
	}
	err := os.Link(source, target)
	if !errors.Is(err, syscall.EXDEV) {
		return err
	}
	compiled, err := os.ReadFile(filepath.Clean(source))
	if err != nil {
		return err
	}
	return write(target, compiled)
}

func write(
	target string,
	compiled []byte,
) (
	err error,
) {
	root, err := os.OpenRoot(filepath.Dir(target))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return root.WriteFile(filepath.Base(target), compiled, cacheMode)
}
