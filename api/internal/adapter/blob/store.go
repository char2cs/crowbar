package blob

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
		refs ...string,
	) error
}

func (s *blob) Naming() func() {
	s.refs.RLock()
	return s.refs.RUnlock
}

func (s *blob) Collect(
	ctx context.Context,
	refs ...string,
) error {
	s.refs.Lock()
	defer s.refs.Unlock()
	unheld, err := s.unheld(ctx, refs)
	if err != nil {
		return err
	}
	failures := make([]error, 0, len(unheld))
	for _, ref := range unheld {
		failures = append(failures, s.remove(ref))
	}
	return errors.Join(failures...)
}

func (s *blob) unheld(
	ctx context.Context,
	refs []string,
) (
	unheld []string,
	err error,
) {
	unheld = slices.Compact(slices.Sorted(slices.Values(refs)))
	for _, holds := range s.holders {
		if len(unheld) == 0 {
			return nil, nil
		}
		held, err := holds(ctx, unheld)
		if err != nil {
			return nil, err
		}
		unheld = slices.DeleteFunc(unheld, func(ref string) bool { return held[ref] })
	}
	return unheld, nil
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
