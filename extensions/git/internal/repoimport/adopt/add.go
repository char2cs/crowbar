package adopt

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/reject"
)

const (
	reasonOutsideSpace  = "Not inside this Space"
	reasonNotRepository = "not a git repository"
)

func (s *Adder) Add(req locale.Request) (
	key string,
	err error,
) {
	space, err := s.Deps.Spaces.Get(req.Space)
	if err != nil {
		return "", fmt.Errorf("repoimport: space %s: %w", req.Space, err)
	}
	top, err := s.topLevel(space, req.Path)
	if err != nil {
		return "", err
	}
	key = owner.RepoKey(top)
	stored, found, err := s.Stored(req.Space, key)
	if err != nil {
		return "", err
	}
	if found && stored.Spec.ForThread != nil {
		return key, nil
	}
	if !found {
		stored, err = s.Create(req, top)
	}
	if err != nil {
		return "", err
	}
	return key, s.finish(space, stored, top)
}

func (s *Adder) topLevel(
	space locale.Space,
	path string,
) (
	top string,
	err error,
) {
	if !owner.Inside(space.Root, path) {
		return "", reject.RefusedError{Reason: reasonOutsideSpace}
	}
	top, found, err := s.Deps.Repos.TopLevel(path)
	if err != nil {
		return "", fmt.Errorf("repoimport: top level %s: %w", path, err)
	}
	if !found {
		return "", reject.RefusedError{Reason: reasonNotRepository}
	}
	if !owner.Inside(space.Root, top) {
		return "", reject.RefusedError{Reason: reasonOutsideSpace}
	}
	return top, nil
}

func (s *Adder) finish(
	space locale.Space,
	stored store.Stored,
	top string,
) error {
	stored, err := s.Mint(space.ID, stored)
	if err != nil {
		return err
	}
	failures := []error{s.Mark(space.ID, stored, top)}
	failures = append(failures, s.Provision(space, top))
	failures = append(failures, s.Deps.Reconciler.ReconcileRepo(space.ID, stored.Spec.Key))
	return errors.Join(failures...)
}
