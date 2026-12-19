package folder

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Service struct {
	deps Deps
}

func New(deps Deps) *Service {
	return &Service{deps: deps}
}

func (s *Service) members(space string) (
	members []folderowner.Member,
	err error,
) {
	listed, err := s.deps.Listing.List(space)
	if err != nil {
		return nil, fmt.Errorf("folder: list: %w", err)
	}
	for _, folder := range listed {
		owner, found := folderowner.ParseKey(folder.Spec.Key)
		if found {
			members = append(members, folderowner.Member{Stored: folder, Owner: owner})
		}
	}
	return members, nil
}

func (s *Service) apply(
	space string,
	current store.Stored,
	next record.Spec,
) error {
	if reflect.DeepEqual(current.Spec, next) {
		return nil
	}
	if _, err := s.deps.Upserts.Upsert(space, next, current.Rev); err != nil {
		return fmt.Errorf("folder: upsert %s: %w", next.Key, err)
	}
	return nil
}

func (s *Service) pushIgnores(
	space string,
	m folderowner.Member,
) error {
	root, found := pathOf(m)
	if !found || m.Owner.Kind == folderowner.KindPlaceholder {
		return nil
	}
	patterns, err := s.patternsOf(m, root)
	if err != nil {
		return fmt.Errorf("folder: ignore files %s: %w", root, err)
	}
	err = s.deps.Patterns.SetIgnorePatterns(space, m.Spec.Key, patterns)
	var refused failure.RefusedError
	if errors.As(err, &refused) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("folder: ignore patterns %s: %w", m.Spec.Key, err)
	}
	return nil
}

func (s *Service) patternsOf(
	m folderowner.Member,
	root string,
) (
	patterns []string,
	err error,
) {
	if m.Owner.Kind == folderowner.KindRepo {
		return repo.CollectRepo(s.deps.Files, root)
	}
	return repo.CollectCheckout(s.deps.Files, root)
}
