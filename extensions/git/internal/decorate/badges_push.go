package decorate

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
)

const (
	settingFileTree = "git.showGitStatusInFileTree"
	settingCompact  = "git.compactGitStatusBadges"
	settingOff      = "false"
	settingOn       = "true"
)

func (s *Service) pushBadges(checkout Checkout) error {
	previous, err := s.deps.Marked.Badged(checkout.Folder)
	if err != nil {
		return fmt.Errorf("decorate: badged %s: %w", checkout.Folder, err)
	}
	pushed, err := s.pushAll(checkout.Space, s.badgesOf(checkout))
	if err != nil {
		return err
	}
	if err := s.clearStale(checkout.Space, previous, pushed); err != nil {
		return err
	}
	if err := s.deps.Marked.Record(checkout.Folder, pushed); err != nil {
		return fmt.Errorf("decorate: record %s: %w", checkout.Folder, err)
	}
	return nil
}

func (s *Service) badgesOf(checkout Checkout) (badges map[string]Badge) {
	badges = map[string]Badge{}
	for _, entry := range checkout.Entries {
		if entry.Kind == KindIgnored {
			badges[absolute(checkout, entry.Path)] = Badge{Tone: ToneMuted}
		}
	}
	if s.setting(settingFileTree) == settingOff {
		return badges
	}
	compact := s.setting(settingCompact) == settingOn
	for rel, status := range marksOf(checkout.Entries) {
		badge := status.badge()
		badge.Compact = compact
		badges[absolute(checkout, rel)] = badge
	}
	return badges
}

func (s *Service) setting(key string) string {
	value, _ := s.deps.Settings.Get(key)
	return value
}

func absolute(
	checkout Checkout,
	rel string,
) string {
	return filepath.Join(checkout.Path, rel)
}

func (s *Service) pushAll(
	space string,
	badges map[string]Badge,
) (
	pushed []string,
	err error,
) {
	for _, file := range slices.Sorted(maps.Keys(badges)) {
		badge := badges[file]
		err := s.set(fileTarget(space, file), surfaceBadges, []Decoration{{Badge: &badge}})
		var full FullError
		if errors.As(err, &full) {
			continue
		}
		if err != nil {
			return nil, err
		}
		pushed = append(pushed, file)
	}
	return pushed, nil
}

func (s *Service) clearStale(
	space string,
	previous []string,
	pushed []string,
) error {
	for _, file := range previous {
		if slices.Contains(pushed, file) {
			continue
		}
		if err := s.clear(fileTarget(space, file), surfaceBadges); err != nil {
			return err
		}
	}
	return nil
}

func fileTarget(
	space string,
	file string,
) Target {
	return Target{Kind: TargetFile, ID: space, Path: file}
}
