package decorate

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	decoratemark "github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

const (
	settingFileTree = "git.showGitStatusInFileTree"
	settingCompact  = "git.compactGitStatusBadges"
	settingOff      = "false"
	settingOn       = "true"
)

func (s *decorator) pushBadges(current checkout.Checkout) error {
	previous, err := s.deps.Marked.Badged(current.Folder)
	if err != nil {
		return fmt.Errorf("decorate: badged %s: %w", current.Folder, err)
	}
	pushed, err := s.pushAll(current.Space, s.badgesOf(current))
	if err != nil {
		return err
	}
	if err := s.clearStale(current.Space, previous, pushed); err != nil {
		return err
	}
	if slices.Equal(previous, pushed) {
		return nil
	}
	if err := s.deps.Marked.Record(current.Folder, pushed); err != nil {
		return fmt.Errorf("decorate: record %s: %w", current.Folder, err)
	}
	return nil
}

func (s *decorator) badgesOf(current checkout.Checkout) (badges map[string]view.Badge) {
	badges = map[string]view.Badge{}
	for _, entry := range current.Entries {
		if entry.Kind == decoratemark.KindIgnored {
			badges[absolute(current, entry.Path)] = view.Badge{Tone: view.ToneMuted}
		}
	}
	if s.setting(settingFileTree) == settingOff {
		return badges
	}
	compact := s.setting(settingCompact) == settingOn
	for rel, status := range decoratemark.Of(current.Entries) {
		badge := status.Badge()
		badge.Compact = compact
		badges[absolute(current, rel)] = badge
	}
	return badges
}

func (s *decorator) setting(key string) string {
	value, _ := s.deps.Settings.Get(key)
	return value
}

func absolute(
	current checkout.Checkout,
	rel string,
) string {
	return filepath.Join(current.Path, rel)
}

func (s *decorator) pushAll(
	space string,
	badges map[string]view.Badge,
) (
	pushed []string,
	err error,
) {
	for _, file := range slices.Sorted(maps.Keys(badges)) {
		badge := badges[file]
		err := s.set(fileTarget(space, file), target.SurfaceBadges, []view.Decoration{{Badge: &badge}})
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

func (s *decorator) clearStale(
	space string,
	previous []string,
	pushed []string,
) error {
	kept := make(map[string]bool, len(pushed))
	for _, file := range pushed {
		kept[file] = true
	}
	for _, file := range previous {
		if kept[file] {
			continue
		}
		if err := s.clear(fileTarget(space, file), target.SurfaceBadges); err != nil {
			return err
		}
	}
	return nil
}

func fileTarget(
	space string,
	file string,
) target.Target {
	return target.Target{Kind: target.File, ID: space, Path: file}
}
