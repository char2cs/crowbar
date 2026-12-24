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
	files, badge, conflicted := s.badgesOf(current)
	had, gone := recorded(current, previous)
	if err := s.clearAll(current.Space, append(gone, released(current, had, badge, conflicted)...)); err != nil {
		return err
	}
	pushed, err := s.pushAll(current, inPriority(files, conflicted), badge, had)
	if err != nil {
		return err
	}
	slices.SortFunc(pushed, strings.Compare)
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
	files []string,
	badge func(rel string) (view.Badge, bool),
	conflicted map[string]bool,
) {
	ignored := map[string]bool{}
	for _, entry := range current.Entries {
		if entry.Kind == decoratemark.KindIgnored {
			ignored[path.Clean(entry.Path)] = true
		}
	}
	shown := current.Entries
	if s.setting(settingFileTree) == settingOff {
		shown = nil
	}
	compact := s.setting(settingCompact) == settingOn
	marks := decoratemark.Of(shown)
	conflicted = map[string]bool{}
	files = make([]string, 0, len(marks)+len(ignored))
	for rel, status := range marks {
		files = append(files, rel)
		if status.Conflicted() {
			conflicted[rel] = true
		}
	}
	for rel := range ignored {
		if _, marked := marks[rel]; !marked {
			files = append(files, rel)
		}
	}
	badge = func(rel string) (view.Badge, bool) {
		status, marked := marks[rel]
		if !marked {
			return view.Badge{Tone: view.ToneMuted}, ignored[rel]
		}
		shown := status.Badge()
		shown.Compact = compact
		return shown, true
	}
	return files, badge, conflicted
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
	files []string,
	conflicted map[string]bool,
) (ordered []string) {
	slices.SortFunc(files, strings.Compare)
	ordered = make([]string, 0, len(files))
	var rest []string
	for _, file := range files {
		if conflicted[file] {
			ordered = append(ordered, file)
			continue
		}
		rest = append(rest, file)
	}
	return append(ordered, rest...)
}

func released(
	current checkout.Checkout,
	had map[string]bool,
	badge func(rel string) (view.Badge, bool),
	conflicted map[string]bool,
) (files []string) {
	arriving := 0
	for rel := range conflicted {
		if !had[rel] {
			arriving++
		}
	}
	var yielding []string
	for _, rel := range slices.SortedFunc(maps.Keys(had), strings.Compare) {
		if _, kept := badge(rel); !kept {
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
	files []string,
	badge func(rel string) (view.Badge, bool),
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
		drawn, _ := badge(file)
		shown := []view.Decoration{{Badge: &drawn}}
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
