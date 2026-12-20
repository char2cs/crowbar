package adopt

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/store"
)

const (
	reasonOutsideSpace  = "Not inside this Space"
	reasonNotRepository = "not a git repository"
)

func (s *adopter) Add(req locale.Request) (
	key string,
	err error,
) {
	space, err := s.spaces.Get(req.Space)
	if err != nil {
		return "", fmt.Errorf("repoimport: space %s: %w", req.Space, err)
	}
	top, err := s.topLevel(space, req.Path)
	if err != nil {
		return "", err
	}
	key = owner.RepoKey(top)
	stored, found, err := s.lookup.Stored(req.Space, key)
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
	return key, s.finisher.Finish(space, stored, top)
}

func (s *adopter) topLevel(
	space locale.Space,
	path string,
) (
	top string,
	err error,
) {
	if !owner.Inside(space.Root, path) {
		return "", reject.RefusedError{Reason: reasonOutsideSpace}
	}
	top, found, err := s.repos.TopLevel(path)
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

type adopter struct {
	spaces   locale.Spaces
	repos    store.Repos
	lookup   setup.Lookup
	creator  mint.Creator
	finisher Finisher
}

func New(
	spaces locale.Spaces,
	repos store.Repos,
	lookup setup.Lookup,
	creator mint.Creator,
	finisher Finisher,
) Adder {
	return &adopter{spaces: spaces, repos: repos, lookup: lookup, creator: creator, finisher: finisher}
}
