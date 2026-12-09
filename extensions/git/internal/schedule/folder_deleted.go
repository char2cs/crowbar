package schedule

import (
	"errors"
	"fmt"
)

const (
	lockPrefix      = "locks/"
	reviewPrefix    = "review/"
	reviewSeparator = "/"
	surfaceSubtitle = "row.subtitle"
	surfaceBadges   = "row.badges"
)

func (s *Service) FolderDeleted(
	space string,
	id string,
	key string,
) error {
	return errors.Join(
		s.dropStorage(key),
		s.clearFolder(id),
		s.clearBadges(space, id),
	)
}

func (s *Service) dropStorage(key string) error {
	reviews, err := s.deps.Storage.List(reviewPrefix + key + reviewSeparator)
	if err != nil {
		return fmt.Errorf("schedule: list review records of %s: %w", key, err)
	}
	var failures []error
	for _, record := range append(reviews, lockPrefix+key) {
		failures = append(failures, s.deps.Storage.Delete(record))
	}
	return errors.Join(failures...)
}

func (s *Service) clearFolder(id string) error {
	target := Target{Kind: TargetFolder, ID: id}
	return errors.Join(
		s.deps.Decorations.Clear(target, surfaceSubtitle),
		s.deps.Decorations.Clear(target, surfaceBadges),
	)
}

func (s *Service) clearBadges(
	space string,
	id string,
) error {
	files, err := s.deps.Marked.Badged(id)
	if err != nil {
		return fmt.Errorf("schedule: badged %s: %w", id, err)
	}
	var failures []error
	for _, file := range files {
		target := Target{Kind: TargetFile, ID: space, Path: file}
		failures = append(failures, s.deps.Decorations.Clear(target, surfaceBadges))
	}
	if len(files) > 0 {
		failures = append(failures, s.deps.Marked.Record(id, nil))
	}
	return errors.Join(failures...)
}
