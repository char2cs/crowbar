package ignore_test

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
)

const (
	space    = "space"
	repoKey  = "git:repo"
	treeKey  = "git:tree"
	repoRoot = "/work/repo"
	treeRoot = "/work/tree"
)

var errBoom = errors.New("boom")

type world struct {
	files     map[string]string
	listing   string
	listErr   error
	pushErr   error
	badgeErr  error
	readErr   error
	patterns  map[string][]string
	pushes    int
	badges    map[string]ignore.Badge
	listCalls [][]string
}

func newWorld() *world {
	return &world{
		files:    map[string]string{},
		patterns: map[string][]string{},
		badges:   map[string]ignore.Badge{},
	}
}

func (w *world) syncer() *ignore.Syncer {
	return ignore.New(ignore.Deps{Files: w, Runner: w, Patterns: w, Badges: w})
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
	entries []ignore.Entry,
	err error,
) {
	if w.readErr != nil {
		return nil, w.readErr
	}
	dirs := map[string]bool{}
	var names []string
	for name := range w.files {
		rest, inside := strings.CutPrefix(name, dir+"/")
		if !inside {
			continue
		}
		head, _, nested := strings.Cut(rest, "/")
		if !slices.Contains(names, head) {
			names = append(names, head)
		}
		dirs[head] = dirs[head] || nested
	}
	slices.Sort(names)
	for _, name := range names {
		entries = append(entries, ignore.Entry{Name: name, Dir: dirs[name]})
	}
	return entries, nil
}

func (w *world) Run(
	dir string,
	args ...string,
) (
	stdout string,
	err error,
) {
	w.listCalls = append(w.listCalls, append([]string{dir}, args...))
	return w.listing, w.listErr
}

func (w *world) SetIgnorePatterns(
	_ string,
	key string,
	patterns []string,
) error {
	if w.pushErr != nil {
		return w.pushErr
	}
	w.pushes++
	w.patterns[key] = slices.Clone(patterns)
	return nil
}

func (w *world) Set(
	_ string,
	key string,
	badge ignore.Badge,
) error {
	if w.badgeErr != nil {
		return w.badgeErr
	}
	w.badges[key] = badge
	return nil
}

func (w *world) Clear(
	_ string,
	key string,
) error {
	delete(w.badges, key)
	return nil
}

func repo() ignore.Checkout {
	return ignore.Checkout{Key: repoKey, Root: repoRoot, Kind: ignore.KindRepo, BadgeKey: repoKey}
}

func tree() ignore.Checkout {
	return ignore.Checkout{Key: treeKey, Root: treeRoot, Kind: ignore.KindWorktree, BadgeKey: repoKey}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func manyLines(count int) string {
	lines := make([]string, 0, count)
	for index := range count {
		lines = append(lines, fmt.Sprintf("pattern-%d", index))
	}
	return strings.Join(lines, "\n")
}

func TestSyncPushesOnlyWhenPatternsChanged(t *testing.T) {
	w := newWorld()
	w.files[repoRoot+"/.gitignore"] = "a\n"
	syncer := w.syncer()
	for range 2 {
		requireNoError(t, syncer.Sync(space, repo()))
	}
	if w.pushes != 1 {
		t.Fatalf("pushes = %d, want 1", w.pushes)
	}
	w.files[repoRoot+"/.gitignore"] = "b\n"
	requireNoError(t, syncer.Sync(space, repo()))
	if w.pushes != 2 || w.patterns[repoKey][0] != "b" {
		t.Fatalf("pushes = %d patterns = %q", w.pushes, w.patterns[repoKey])
	}
}

func TestSyncRefusedPushIsTolerated(t *testing.T) {
	w := newWorld()
	w.pushErr = ignore.RefusedError{Reason: "no grant"}
	syncer := w.syncer()
	requireNoError(t, syncer.Sync(space, repo()))
	w.pushErr = nil
	requireNoError(t, syncer.Sync(space, repo()))
	if w.pushes != 1 {
		t.Fatalf("refused push was recorded: pushes = %d", w.pushes)
	}
}

type failureCase struct {
	name  string
	setup func(*world)
}

func (c failureCase) run(t *testing.T) {
	w := newWorld()
	c.setup(w)
	if err := w.syncer().Sync(space, repo()); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestSyncFailures(t *testing.T) {
	tests := []failureCase{
		{name: "push error", setup: func(w *world) { w.pushErr = errBoom }},
		{name: "list error", setup: func(w *world) {
			w.files[repoRoot+"/.gitignore"] = manyLines(1001)
			w.listErr = errBoom
		}},
		{name: "badge error", setup: func(w *world) {
			w.files[repoRoot+"/.gitignore"] = manyLines(1001)
			w.listing = manyLines(1001)
			w.badgeErr = errBoom
		}},
		{name: "unreadable directory", setup: func(w *world) { w.readErr = errBoom }},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

func TestSyncOverCapTwiceKeepsPreviousListAndFlagsRepoRow(t *testing.T) {
	w := newWorld()
	w.files[treeRoot+"/.gitignore"] = "keep\n"
	syncer := w.syncer()
	requireNoError(t, syncer.Sync(space, tree()))
	w.files[treeRoot+"/.gitignore"] = manyLines(1001)
	w.listing = manyLines(1001)
	requireNoError(t, syncer.Sync(space, tree()))
	if w.patterns[treeKey][0] != "keep" {
		t.Fatalf("previous list lost: %q", w.patterns[treeKey])
	}
	badge, found := w.badges[repoKey]
	warned := badge.Icon == "warning" && badge.Tone == "negative"
	explained := badge.Tooltip != ""
	if !found {
		t.Fatal("no badge on the repo row")
	}
	if !warned || !explained {
		t.Fatalf("badge = %+v found = %v", badge, found)
	}
	w.files[treeRoot+"/.gitignore"] = "fresh\n"
	requireNoError(t, syncer.Sync(space, tree()))
	if _, found = w.badges[repoKey]; found {
		t.Fatal("badge not cleared after the push succeeded")
	}
}

func TestSyncReturnToPushedListClearsBadge(t *testing.T) {
	w := newWorld()
	w.files[treeRoot+"/.gitignore"] = "keep\n"
	syncer := w.syncer()
	requireNoError(t, syncer.Sync(space, tree()))
	w.files[treeRoot+"/.gitignore"] = manyLines(1001)
	w.listing = manyLines(1001)
	requireNoError(t, syncer.Sync(space, tree()))
	if _, found := w.badges[repoKey]; !found {
		t.Fatal("no badge after overflow")
	}
	w.files[treeRoot+"/.gitignore"] = "keep\n"
	requireNoError(t, syncer.Sync(space, tree()))
	if _, found := w.badges[repoKey]; found {
		t.Fatal("badge not cleared after returning to the pushed list")
	}
}
