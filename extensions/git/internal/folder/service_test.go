package folder_test

import (
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

const (
	space    = "space-1"
	repoRoot = "/work/app"
	wtPath   = "/home/u/.crowbar/spaces/space-1/git/feat.1"
)

type world struct {
	folders   map[string]folder.Folder
	removed   []string
	upserts   []folder.Spec
	patterns  map[string][]string
	refreshed []string
	files     map[string]string
	present   map[string]bool
	worktrees []folder.Worktree
	locked    map[string]bool
	verifyErr error
	statErr   error
	pushErr   error
}

func newWorld() *world {
	return &world{
		folders:  map[string]folder.Folder{},
		patterns: map[string][]string{},
		files:    map[string]string{},
		present:  map[string]bool{},
		locked:   map[string]bool{},
	}
}

func (w *world) deps() folder.Deps {
	return folder.Deps{
		Listing:   w,
		Upserts:   w,
		Removals:  w,
		Patterns:  w,
		Git:       w,
		Locks:     w,
		Paths:     w,
		Files:     w,
		Refresher: w,
	}
}

func (w *world) service() *folder.Service {
	return folder.New(w.deps())
}

func (w *world) add(
	key string,
	spec folder.Spec,
) (
	stored folder.Folder,
) {
	spec.Key = key
	stored = folder.Folder{ID: key + "#id", Rev: 1, Spec: spec}
	w.folders[key] = stored
	return stored
}

func (w *world) addRepo() folder.Folder {
	path := repoRoot
	w.present[path] = true
	return w.add(folder.RepoKey(repoRoot), folder.Spec{
		Path:  &path,
		State: folder.State{Phase: folder.PhaseReady},
		Style: folder.Style{Label: "app", Font: folder.FontMono},
	})
}

func (w *world) addWorktree(
	wt string,
	label string,
) folder.Folder {
	path := wt
	w.present[path] = true
	return w.add(folder.WorktreeKey(repoRoot, wt), folder.Spec{
		Path:  &path,
		State: folder.State{Phase: folder.PhaseReady},
		Style: folder.Style{Label: label, Font: folder.FontText, TitleFrom: folder.TitleFromThread},
	})
}

func (w *world) List(string) (
	folders []folder.Folder,
	err error,
) {
	keys := slices.Sorted(maps.Keys(w.folders))
	for _, key := range keys {
		folders = append(folders, w.folders[key])
	}
	return folders, nil
}

func (w *world) Upsert(
	_ string,
	spec folder.Spec,
	rev uint64,
) (
	stored folder.Folder,
	err error,
) {
	current := w.folders[spec.Key]
	if current.Rev != rev {
		return folder.Folder{}, folder.RefusedError{Reason: "stale"}
	}
	w.upserts = append(w.upserts, spec)
	stored = folder.Folder{ID: current.ID, Rev: rev + 1, Detached: current.Detached, Spec: spec}
	w.folders[spec.Key] = stored
	return stored, nil
}

func (w *world) Remove(
	_ string,
	key string,
) error {
	w.removed = append(w.removed, key)
	delete(w.folders, key)
	return nil
}

func (w *world) SetIgnorePatterns(
	_ string,
	key string,
	patterns []string,
) error {
	if w.pushErr != nil {
		return w.pushErr
	}
	w.patterns[key] = slices.Clone(patterns)
	return nil
}

func (w *world) Verify(string) error {
	return w.verifyErr
}

func (w *world) Worktrees(string) (
	worktrees []folder.Worktree,
	err error,
) {
	return w.worktrees, nil
}

func (w *world) Locked(owner string) (
	locked bool,
	err error,
) {
	return w.locked[owner], nil
}

func (w *world) Exists(target string) (
	exists bool,
	err error,
) {
	return w.present[target], w.statErr
}

func (w *world) ReadFile(target string) (
	content []byte,
	err error,
) {
	text, found := w.files[target]
	if !found {
		return nil, fs.ErrNotExist
	}
	return []byte(text), nil
}

func (w *world) ReadDir(dir string) (
	entries []folder.Entry,
	err error,
) {
	seen := map[string]folder.Entry{}
	for file := range w.files {
		rest, inside := strings.CutPrefix(file, dir+"/")
		if !inside {
			continue
		}
		name, _, nested := strings.Cut(rest, "/")
		seen[name] = folder.Entry{Name: name, Dir: nested}
	}
	for _, name := range slices.Sorted(maps.Keys(seen)) {
		entries = append(entries, seen[name])
	}
	return entries, nil
}

func (w *world) Refresh(
	_ string,
	target folder.Folder,
) error {
	w.refreshed = append(w.refreshed, target.Spec.Key)
	return nil
}

func refusal() error {
	return folder.RefusedError{Reason: "outside fs grant"}
}
