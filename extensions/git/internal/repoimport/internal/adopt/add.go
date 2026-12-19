package adopt

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/stamp"
)

const (
	reasonOutsideSpace  = "Not inside this Space"
	reasonNotRepository = "not a git repository"
)

func (s *adder) Add(req locale.Request) (
	key string,
	err error,
) {
	space, err := s.session.Deps.Spaces.Get(req.Space)
	if err != nil {
		return "", fmt.Errorf("repoimport: space %s: %w", req.Space, err)
	}
	top, err := s.topLevel(space, req.Path)
	if err != nil {
		return "", err
	}
	key = folder.RepoKey(top)
	stored, found, err := s.session.Stored(req.Space, key)
	if err != nil {
		return "", err
	}
	if found && stored.Spec.ForThread != nil {
		return key, nil
	}
	if !found {
		stored, err = s.creator.Create(req, top)
	}
	if err != nil {
		return "", err
	}
	return key, s.finish(space, stored, top)
}

func (s *adder) topLevel(
	space locale.Space,
	path string,
) (
	top string,
	err error,
) {
	if !folder.Inside(space.Root, path) {
		return "", reject.RefusedError{Reason: reasonOutsideSpace}
	}
	top, found, err := s.session.Deps.Repos.TopLevel(path)
	if err != nil {
		return "", fmt.Errorf("repoimport: top level %s: %w", path, err)
	}
	if !found {
		return "", reject.RefusedError{Reason: reasonNotRepository}
	}
	if !folder.Inside(space.Root, top) {
		return "", reject.RefusedError{Reason: reasonOutsideSpace}
	}
	return top, nil
}

func (s *adder) finish(
	space locale.Space,
	stored folder.Stored,
	top string,
) error {
	stored, err := s.creator.Mint(space.ID, stored)
	if err != nil {
		return err
	}
	failures := []error{s.marker.Mark(space.ID, stored, top)}
	failures = append(failures, s.protector.Provision(space, top))
	failures = append(failures, s.session.Deps.Reconciler.ReconcileRepo(space.ID, stored.Spec.Key))
	return errors.Join(failures...)
}

type adder struct {
	session   *setup.Session
	creator   mint.Creator
	marker    stamp.Marker
	protector guard.Protector
}

func New(
	session *setup.Session,
	creator mint.Creator,
	marker stamp.Marker,
	protector guard.Protector,
) Adder {
	return &adder{session: session, creator: creator, marker: marker, protector: protector}
}
