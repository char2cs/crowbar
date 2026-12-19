package repoimport

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

func (s *Service) create(
	req Request,
	top string,
) (
	stored store.Stored,
	err error,
) {
	if err = s.refuseElsewhere(req.Space, top); err != nil {
		return store.Stored{}, err
	}
	spec := record.Spec{
		Key:   owner.RepoKey(top),
		Path:  &top,
		Style: record.Style{Label: labelOf(req.Name, top), Font: record.FontMono, TitleFrom: record.TitleFromLabel},
		State: record.State{Phase: record.PhaseReady},
	}
	return s.upsert(req.Space, spec, 0)
}

func (s *Service) refuseElsewhere(
	space string,
	top string,
) error {
	for _, other := range s.deps.Spaces.List() {
		if other.ID == space {
			continue
		}
		_, found, err := s.stored(other.ID, owner.RepoKey(top))
		if err != nil {
			return err
		}
		if found {
			return RefusedError{Reason: fmt.Sprintf(reasonAlreadyAdded, other.Name)}
		}
	}
	return nil
}

func (s *Service) mint(
	space string,
	stored store.Stored,
) (
	minted store.Stored,
	err error,
) {
	if stored.Spec.ForThread != nil {
		return stored, nil
	}
	id, err := s.homeThread(space, stored.Spec.Key)
	if err != nil {
		return store.Stored{}, err
	}
	spec := stored.Spec
	spec.ForThread = &id
	return s.upsert(space, spec, stored.Rev)
}

func (s *Service) homeThread(
	space string,
	key string,
) (
	id string,
	err error,
) {
	existing, err := s.deps.Threads.List(key)
	if err != nil {
		return "", fmt.Errorf("repoimport: threads of %s: %w", key, err)
	}
	if len(existing) > 0 {
		return existing[0], nil
	}
	id, err = s.deps.Threads.Create(space, key)
	if err != nil {
		return "", fmt.Errorf("repoimport: thread for %s: %w", key, err)
	}
	return id, nil
}

func (s *Service) upsert(
	space string,
	spec record.Spec,
	rev uint64,
) (
	stored store.Stored,
	err error,
) {
	stored, err = s.deps.Upserts.Upsert(space, spec, rev)
	if err != nil {
		return store.Stored{}, fmt.Errorf("repoimport: upsert %s: %w", spec.Key, err)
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
