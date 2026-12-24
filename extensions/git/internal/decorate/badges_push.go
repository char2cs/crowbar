package decorate

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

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
	badges, conflicted := s.badgesOf(current)
	had, gone := recorded(current, previous)
	if err := s.clearAll(current.Space, append(gone, released(current, had, badges, conflicted)...)); err != nil {
		return err
	}
	pushed, err := s.pushAll(current, badges, inPriority(badges, conflicted), had)
	if err != nil {
		return err
	}
	slices.Sort(pushed)
	for i, rel := range pushed {
		pushed[i] = absolute(current, rel)
	}
	if slices.Equal(previous, pushed) {
		return nil
	}
	if err := s.deps.Marked.Record(current.Folder, pushed); err != nil {
		return fmt.Errorf("decorate: record %s: %w", current.Folder, err)
	}
	return nil
}

func (s *decorator) badgesOf(current checkout.Checkout) (
	badges map[string]view.Badge,
	conflicted map[string]bool,
) {
	badges, conflicted = map[string]view.Badge{}, map[string]bool{}
	for _, entry := range current.Entries {
		if entry.Kind == decoratemark.KindIgnored {
			badges[path.Clean(entry.Path)] = view.Badge{Tone: view.ToneMuted}
		}
	}
	if s.setting(settingFileTree) == settingOff {
		return badges, conflicted
	}
	compact := s.setting(settingCompact) == settingOn
	for rel, status := range decoratemark.Of(current.Entries) {
		badge := status.Badge()
		badge.Compact = compact
		badges[rel] = badge
		if status.Conflicted() {
			conflicted[rel] = true
		}
	}
	return badges, conflicted
}

func recorded(
	current checkout.Checkout,
	previous []string,
) (
	had map[string]bool,
	gone []string,
) {
	had = make(map[string]bool, len(previous))
	root := strings.TrimSuffix(filepath.Clean(current.Path), string(filepath.Separator)) + string(filepath.Separator)
	for _, file := range previous {
		rel, inside := strings.CutPrefix(file, root)
		if !inside {
			gone = append(gone, file)
			continue
		}
		had[rel] = true
	}
	return had, gone
}

func inPriority(
	badges map[string]view.Badge,
	conflicted map[string]bool,
) (files []string) {
	files = make([]string, 0, len(badges))
	var rest []string
	for _, file := range slices.Sorted(maps.Keys(badges)) {
		if conflicted[file] {
			files = append(files, file)
			continue
		}
		rest = append(rest, file)
	}
	return append(files, rest...)
}

func released(
	current checkout.Checkout,
	had map[string]bool,
	badges map[string]view.Badge,
	conflicted map[string]bool,
) (files []string) {
	arriving := 0
	for rel := range conflicted {
		if !had[rel] {
			arriving++
		}
	}
	var yielding []string
	for _, rel := range slices.Sorted(maps.Keys(had)) {
		if _, kept := badges[rel]; !kept {
			files = append(files, absolute(current, rel))
			continue
		}
		if !conflicted[rel] {
			yielding = append(yielding, rel)
		}
	}
	for _, rel := range yielding[max(0, len(yielding)-arriving):] {
		files = append(files, absolute(current, rel))
	}
	return files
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
	current checkout.Checkout,
	badges map[string]view.Badge,
	files []string,
	had map[string]bool,
) (
	pushed []string,
	err error,
) {
	refused := false
	for _, file := range files {
		if refused && !had[file] {
			continue
		}
		badge := badges[file]
		shown := []view.Decoration{{Badge: &badge}}
		err := s.set(fileTarget(current.Space, absolute(current, file)), target.SurfaceBadges, shown)
		var full FullError
		if errors.As(err, &full) {
			refused = true
			continue
		}
		if err != nil {
			return nil, err
		}
		pushed = append(pushed, file)
	}
	return pushed, nil
}

func (s *decorator) clearAll(
	space string,
	files []string,
) error {
	for _, file := range files {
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
