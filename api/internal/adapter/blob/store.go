package blob

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const shardWidth = 2

type Store interface {
	Get(
		ref string,
	) (
		[]byte,
		error,
	)
	Put(
		data []byte,
	) (
		string,
		error,
	)
	Naming() func()
	Collect(
		ctx context.Context,
		ref string,
	) error
}

func (s *blob) Naming() func() {
	s.refs.RLock()
	return s.refs.RUnlock
}

func (s *blob) Collect(
	ctx context.Context,
	ref string,
) error {
	s.refs.Lock()
	defer s.refs.Unlock()
	for _, holds := range s.holders {
		used, err := holds(ctx, ref)
		if err != nil || used {
			return err
		}
	}
	return s.remove(ref)
}

func (s *blob) remove(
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

func (s *blob) pruneShard(
	dir string,
) {
	for _, d := range []string{dir, filepath.Dir(dir)} {
		if d == s.root || os.Remove(d) != nil {
			return
		}
	}
}

func (s *blob) pathFor(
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
