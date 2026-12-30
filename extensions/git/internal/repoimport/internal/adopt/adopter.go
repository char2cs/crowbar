package adopt

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	domainstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wording"
	"github.com/char2cs/crowbar/extensions/guest/problem"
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
	top, real, err := s.topLevel(space, req.Path)
	if err != nil {
		return "", err
	}
	top, stored, found, err := s.existing(space, top, real)
	if err != nil {
		return "", err
	}
	key = owner.RepoKey(top)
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

func (s *adopter) existing(
	space locale.Space,
	top string,
	real string,
) (
	held string,
	stored domainstore.Entry,
	found bool,
	err error,
) {
	stored, found, err = s.lookup.Stored(space.ID, owner.RepoKey(top))
	settled := found || real == top
	if err != nil || settled {
		return top, stored, found, err
	}
	stored, found, err = s.lookup.Stored(space.ID, owner.RepoKey(real))
	if err != nil || !found {
		return top, stored, found, err
	}
	return real, stored, true, nil
}

func (s *adopter) topLevel(
	space locale.Space,
	path string,
) (
	top string,
	real string,
	err error,
) {
	real, found, err := s.repos.TopLevel(path)
	failed := err != nil || !found
	if failed && !owner.Inside(space.Root, path) {
		return "", "", reject.RefusedError{Reason: reasonOutsideSpace}
	}
	if err != nil {
		return "", "", s.unreadable(path, err)
	}
	if !found {
		return "", "", reject.RefusedError{Reason: s.refusalOf(path)}
	}
	top, err = s.repos.Spelled(real, space.Root, real)
	if err != nil {
		return "", "", fmt.Errorf("repoimport: judge %s: %w", real, err)
	}
	if !owner.Inside(space.Root, top) {
		return "", "", reject.RefusedError{Reason: reasonOutsideSpace}
	}
	return top, real, nil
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
		return problem.Error{Kind: kind, Message: wording.Readable(cause)}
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
