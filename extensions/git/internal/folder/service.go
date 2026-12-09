package folder

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
)

type Service struct {
	deps   Deps
	pushed map[string][]string
}

func New(deps Deps) *Service {
	return &Service{deps: deps, pushed: map[string][]string{}}
}

func (s *Service) members(space string) (
	members []member,
	err error,
) {
	listed, err := s.deps.Listing.List(space)
	if err != nil {
		return nil, fmt.Errorf("folder: list: %w", err)
	}
	for _, folder := range listed {
		owner, found := ParseKey(folder.Spec.Key)
		if found {
			members = append(members, member{Stored: folder, owner: owner})
		}
	}
	return members, nil
}

func (s *Service) apply(
	space string,
	current Stored,
	next Spec,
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
	m member,
) error {
	root, found := pathOf(m)
	if !found || m.owner.Kind == KindPlaceholder {
		return nil
	}
	patterns, err := s.patternsOf(m, root)
	if err != nil {
		return fmt.Errorf("folder: ignore files %s: %w", root, err)
	}
	if slices.Equal(s.pushed[m.ID], patterns) {
		return nil
	}
	err = s.deps.Patterns.SetIgnorePatterns(space, m.Spec.Key, patterns)
	var refused RefusedError
	if errors.As(err, &refused) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("folder: ignore patterns %s: %w", m.Spec.Key, err)
	}
	s.pushed[m.ID] = patterns
	return nil
}

func (s *Service) patternsOf(
	m member,
	root string,
) (
	patterns []string,
	err error,
) {
	if m.owner.Kind == KindRepo {
		return collectRepo(s.deps.Files, root)
	}
	return collectCheckout(s.deps.Files, root)
}
