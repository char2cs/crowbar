package blob

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func (s *Store) Get(
	ref string,
) (
	[]byte,
	error,
) {
	path, dir := s.pathFor(ref)
	if path == "" {
		return nil, ErrNotFound
	}
	return readBlob(dir, filepath.Base(path))
}

func readBlob(
	dir string,
	name string,
) (
	[]byte,
	error,
) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, readError(err)
	}
	data, readErr := root.ReadFile(name)
	closeErr := root.Close()
	if joined := errors.Join(readErr, closeErr); joined != nil {
		return nil, readError(joined)
	}
	return data, nil
}

func readError(
	err error,
) error {
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotFound
	}
	return fmt.Errorf("blob: read: %w", err)
}
