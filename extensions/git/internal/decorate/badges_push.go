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
	slices.SortFunc(pushed, strings.Compare)
	root := rootOf(current)
	for i, rel := range pushed {
		pushed[i] = root + rel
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
	conflicted map[string]struct{},
) {
	badges, conflicted = make(map[string]view.Badge, len(current.Entries)), map[string]struct{}{}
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
			conflicted[rel] = struct{}{}
		}
	}
	return badges, conflicted
}

func recorded(
	current checkout.Checkout,
	previous []string,
) (
	had map[string]struct{},
	gone []string,
) {
	had = make(map[string]struct{}, len(previous))
	root := rootOf(current)
	for _, file := range previous {
		rel, inside := strings.CutPrefix(file, root)
		if !inside {
			gone = append(gone, file)
			continue
		}
		had[rel] = struct{}{}
	}
	return had, gone
}

func inPriority(
	badges map[string]view.Badge,
	conflicted map[string]struct{},
) (files []string) {
	files = make([]string, 0, len(badges))
	var rest []string
	for _, file := range slices.SortedFunc(maps.Keys(badges), strings.Compare) {
		if _, first := conflicted[file]; first {
			files = append(files, file)
			continue
		}
		rest = append(rest, file)
	}
	return append(files, rest...)
}

func released(
	current checkout.Checkout,
	had map[string]struct{},
	badges map[string]view.Badge,
	conflicted map[string]struct{},
) (files []string) {
	arriving := 0
	for rel := range conflicted {
		if _, held := had[rel]; !held {
			arriving++
		}
	}
	root := rootOf(current)
	var yielding []string
	for _, rel := range slices.SortedFunc(maps.Keys(had), strings.Compare) {
		if _, kept := badges[rel]; !kept {
			files = append(files, root+rel)
			continue
		}
		if _, first := conflicted[rel]; !first {
			yielding = append(yielding, rel)
		}
	}
	for _, rel := range yielding[max(0, len(yielding)-arriving):] {
		files = append(files, root+rel)
	}
	return files
}

func (s *decorator) setting(key string) string {
	value, _ := s.deps.Settings.Get(key)
	return value
}

func rootOf(current checkout.Checkout) string {
	separator := string(filepath.Separator)
	return strings.TrimSuffix(filepath.Clean(current.Path), separator) + separator
}

func (s *decorator) pushAll(
	current checkout.Checkout,
	badges map[string]view.Badge,
	files []string,
	had map[string]struct{},
) (
	pushed []string,
	err error,
) {
	root := rootOf(current)
	refused := false
	for _, file := range files {
		if _, held := had[file]; refused && !held {
			continue
		}
		badge := badges[file]
		shown := []view.Decoration{{Badge: &badge}}
		err := s.set(fileTarget(current.Space, root+file), target.SurfaceBadges, shown)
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
