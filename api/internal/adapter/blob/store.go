package blob

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const shardWidth = 2

type Store struct {
	root string
	refs sync.RWMutex
}

func (s *Store) Naming() func() {
	s.refs.RLock()
	return s.refs.RUnlock
}

func (s *Store) Collect(
	ref string,
	inUse func(string) (bool, error),
) error {
	s.refs.Lock()
	defer s.refs.Unlock()
	used, err := inUse(ref)
	if err != nil {
		return err
	}
	if used {
		return nil
	}
	return s.remove(ref)
}

func (s *Store) remove(
	ref string,
) error {
	path, dir := s.pathFor(ref)
	if path == "" {
		return nil
	}
	removeErr := os.Remove(path)
	isMissing := errors.Is(removeErr, os.ErrNotExist)
	if removeErr != nil && !isMissing {
		return fmt.Errorf("blob: delete: %w", removeErr)
	}
	s.pruneShard(dir)
	return nil
}

func (s *Store) pruneShard(
	dir string,
) {
	for _, d := range []string{dir, filepath.Dir(dir)} {
		if d == s.root || os.Remove(d) != nil {
			return
		}
	}
}

func (s *Store) pathFor(
	ref string,
) (
	string,
	string,
) {
	if !ValidRef(ref) {
		return "", ""
	}
	digest := ref[len(RefPrefix):]
	dir := filepath.Join(s.root, digest[:shardWidth], digest[shardWidth:2*shardWidth])
	return filepath.Join(dir, digest), dir
}
