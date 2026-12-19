package mint

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/store"
)

const reasonAlreadyAdded = "this repository is already added in the Space “%s”"

func (s *creator) Create(
	req locale.Request,
	top string,
) (
	stored folder.Stored,
	err error,
) {
	if err = s.refuseElsewhere(req.Space, top); err != nil {
		return folder.Stored{}, err
	}
	spec := folder.Spec{
		Key:   folder.RepoKey(top),
		Path:  &top,
		Style: folder.Style{Label: labelOf(req.Name, top), Font: folder.FontMono, TitleFrom: folder.TitleFromLabel},
		State: folder.State{Phase: folder.PhaseReady},
	}
	return s.Upsert(req.Space, spec, 0)
}

func (s *creator) refuseElsewhere(
	space string,
	top string,
) error {
	for _, other := range s.spaces.List() {
		if other.ID == space {
			continue
		}
		_, found, err := s.lookup.Stored(other.ID, folder.RepoKey(top))
		if err != nil {
			return err
		}
		if found {
			return reject.RefusedError{Reason: fmt.Sprintf(reasonAlreadyAdded, other.Name)}
		}
	}
	return nil
}

func (s *creator) Mint(
	space string,
	stored folder.Stored,
) (
	minted folder.Stored,
	err error,
) {
	if stored.Spec.ForThread != nil {
		return stored, nil
	}
	id, err := s.homeThread(space, stored.Spec.Key)
	if err != nil {
		return folder.Stored{}, err
	}
	spec := stored.Spec
	spec.ForThread = &id
	return s.Upsert(space, spec, stored.Rev)
}

func (s *creator) homeThread(
	space string,
	key string,
) (
	id string,
	err error,
) {
	existing, err := s.threads.List(key)
	if err != nil {
		return "", fmt.Errorf("repoimport: threads of %s: %w", key, err)
	}
	if len(existing) > 0 {
		return existing[0], nil
	}
	id, err = s.threads.Create(space, key)
	if err != nil {
		return "", fmt.Errorf("repoimport: thread for %s: %w", key, err)
	}
	return id, nil
}

func (s *creator) Upsert(
	space string,
	spec folder.Spec,
	rev uint64,
) (
	stored folder.Stored,
	err error,
) {
	stored, err = s.upserts.Upsert(space, spec, rev)
	if err != nil {
		return folder.Stored{}, fmt.Errorf("repoimport: upsert %s: %w", spec.Key, err)
	}
	return stored, nil
}

func labelOf(
	name string,
	top string,
) string {
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		return trimmed
	}
	return filepath.Base(top)
}

type creator struct {
	spaces  locale.Spaces
	lookup  setup.Lookup
	threads store.Threads
	upserts folder.Upserts
}

func New(
	spaces locale.Spaces,
	lookup setup.Lookup,
	threads store.Threads,
	upserts folder.Upserts,
) Creator {
	return &creator{spaces: spaces, lookup: lookup, threads: threads, upserts: upserts}
}
