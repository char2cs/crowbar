package repoimport

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

const (
	reasonOutsideSpace  = "Not inside this Space"
	reasonNotRepository = "not a git repository"
	reasonAlreadyAdded  = "this repository is already added in the Space “%s”"
)

func (s *Service) Add(req Request) (
	key string,
	err error,
) {
	space, err := s.deps.Spaces.Get(req.Space)
	if err != nil {
		return "", fmt.Errorf("repoimport: space %s: %w", req.Space, err)
	}
	top, err := s.topLevel(space, req.Path)
	if err != nil {
		return "", err
	}
	key = owner.RepoKey(top)
	stored, found, err := s.stored(req.Space, key)
	if err != nil {
		return "", err
	}
	if found && stored.Spec.ForThread != nil {
		return key, nil
	}
	if !found {
		stored, err = s.create(req, top)
	}
	if err != nil {
		return "", err
	}
	return key, s.finish(space, stored, top)
}

func (s *Service) topLevel(
	space Space,
	path string,
) (
	top string,
	err error,
) {
	if !owner.Inside(space.Root, path) {
		return "", RefusedError{Reason: reasonOutsideSpace}
	}
	top, found, err := s.deps.Repos.TopLevel(path)
	if err != nil {
		return "", fmt.Errorf("repoimport: top level %s: %w", path, err)
	}
	if !found {
		return "", RefusedError{Reason: reasonNotRepository}
	}
	if !owner.Inside(space.Root, top) {
		return "", RefusedError{Reason: reasonOutsideSpace}
	}
	return top, nil
}

func (s *Service) stored(
	space string,
	key string,
) (
	stored store.Stored,
	found bool,
	err error,
) {
	listed, err := s.deps.Listing.List(space)
	if err != nil {
		return store.Stored{}, false, fmt.Errorf("repoimport: list %s: %w", space, err)
	}
	for _, candidate := range listed {
		if candidate.Spec.Key == key {
			return candidate, true, nil
		}
	}
	return store.Stored{}, false, nil
}

func (s *Service) finish(
	space Space,
	stored store.Stored,
	top string,
) error {
	stored, err := s.mint(space.ID, stored)
	if err != nil {
		return err
	}
	failures := []error{s.mark(space.ID, stored, top)}
	failures = append(failures, s.provision(space, top))
	failures = append(failures, s.deps.Reconciler.ReconcileRepo(space.ID, stored.Spec.Key))
	return errors.Join(failures...)
}
