package collect_test

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	push "github.com/char2cs/crowbar/extensions/git/internal/ignore/push"
)

type PatternCase struct {
	Name     string
	Checkout listing.Checkout
	Files    map[string]string
	Want     []string
}

func (c PatternCase) Run(t Reporter) {
	w := New()
	w.Files = c.Files
	RequireNoError(t, w.Syncer().Sync(Space, c.Checkout))
	if got := w.Patterns[c.Checkout.Key]; !slices.Equal(got, c.Want) {
		t.Fatalf("patterns = %q, want %q", got, c.Want)
	}
}

type Reporter interface {
	Helper()
	Fatalf(
		format string,
		args ...any,
	)
}

const (
	Space    = "space"
	RepoKey  = "git:repo"
	TreeKey  = "git:tree"
	RepoRoot = "/work/repo"
	TreeRoot = "/work/tree"
)

type World struct {
	Files     map[string]string
	Listing   string
	ListErr   error
	PushErr   error
	BadgeErr  error
	ReadErr   error
	Patterns  map[string][]string
	Pushes    int
	Badges    map[string]badge.Badge
	ListCalls [][]string
}

func New() *World {
	return &World{
		Files:    map[string]string{},
		Patterns: map[string][]string{},
		Badges:   map[string]badge.Badge{},
	}
}

func (w *World) Syncer() ignore.Syncer {
	return ignore.New(push.Deps{Files: w, Runner: w, Patterns: w, Badges: w})
}

func (w *World) ReadFile(target string) (
	content []byte,
	err error,
) {
	text, found := w.Files[target]
	if !found {
		return nil, fs.ErrNotExist
	}
	return []byte(text), nil
}

func (w *World) ReadDir(dir string) (
	entries []listing.Entry,
	err error,
) {
	if w.ReadErr != nil {
		return nil, w.ReadErr
	}
	dirs := map[string]bool{}
	var names []string
	for name := range w.Files {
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
		entries = append(entries, listing.Entry{Name: name, Dir: dirs[name]})
	}
	return entries, nil
}

func (w *World) Run(
	dir string,
	args ...string,
) (
	stdout string,
	err error,
) {
	w.ListCalls = append(w.ListCalls, append([]string{dir}, args...))
	return w.Listing, w.ListErr
}

func (w *World) SetIgnorePatterns(
	_ string,
	key string,
	patterns []string,
) error {
	if w.PushErr != nil {
		return w.PushErr
	}
	w.Pushes++
	w.Patterns[key] = slices.Clone(patterns)
	return nil
}

func (w *World) Set(
	_ string,
	key string,
	shown badge.Badge,
) error {
	if w.BadgeErr != nil {
		return w.BadgeErr
	}
	w.Badges[key] = shown
	return nil
}

func (w *World) Clear(
	_ string,
	key string,
) error {
	delete(w.Badges, key)
	return nil
}

func Repo() listing.Checkout {
	return listing.Checkout{Key: RepoKey, Root: RepoRoot, Kind: listing.KindRepo, BadgeKey: RepoKey}
}

func Tree() listing.Checkout {
	return listing.Checkout{Key: TreeKey, Root: TreeRoot, Kind: listing.KindWorktree, BadgeKey: RepoKey}
}

func RequireNoError(
	t Reporter,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func ManyLines(count int) string {
	lines := make([]string, 0, count)
	for index := range count {
		lines = append(lines, fmt.Sprintf("pattern-%d", index))
	}
	return strings.Join(lines, "\n")
}
