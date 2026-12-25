package adopt

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/store"
)

const (
	reasonOutsideSpace  = "Not inside this Space"
	reasonNotRepository = "not a git repository"
	reasonNoFolder      = "No folder at that path"
	reasonBare          = "A bare repository has no files to work in. Import a clone of it."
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
	top, found, err := s.repos.TopLevel(path)
	failed := err != nil || !found
	if failed && !owner.Inside(space.Root, path) {
		return "", reject.RefusedError{Reason: reasonOutsideSpace}
	}
	if err != nil {
		return "", s.unreadable(path, err)
	}
	if !found {
		return "", reject.RefusedError{Reason: s.refusalOf(path)}
	}
	if !owner.Inside(space.Root, top) {
		return "", reject.RefusedError{Reason: reasonOutsideSpace}
	}
	return top, nil
}

func (s *adopter) refusalOf(path string) string {
	if s.repos.Bare(path) {
		return reasonBare
	}
	return reasonNotRepository
}

func (s *adopter) unreadable(
	path string,
	cause error,
) error {
	kind := problem.AsError(cause).Kind
	unopenable := kind == problem.KindNotFound || kind == problem.KindFailed
	if !unopenable {
		return problem.Error{Kind: kind, Message: problem.Readable(cause)}
	}
	s.logger.Warn(fmt.Sprintf("repoimport: top level %s: %v", path, cause))
	return reject.RefusedError{Reason: reasonNoFolder}
}

type adopter struct {
	spaces   locale.Spaces
	repos    store.Repos
	lookup   setup.Lookup
	creator  mint.Creator
	finisher Finisher
	logger   store.Logger
}

func New(
	spaces locale.Spaces,
	repos store.Repos,
	lookup setup.Lookup,
	creator mint.Creator,
	finisher Finisher,
	logger store.Logger,
) Adder {
	return &adopter{spaces: spaces, repos: repos, lookup: lookup, creator: creator, finisher: finisher, logger: logger}
}
