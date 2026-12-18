package ignore_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fixture/rootfix"
)

var errBoom = errors.New("boom")

func TestSyncPushesOnlyWhenPatternsChanged(t *testing.T) {
	w := rootfix.NewWorld()
	w.Files[rootfix.RepoRoot+"/.gitignore"] = "a\n"
	syncer := w.Syncer()
	for range 2 {
		rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Repo()))
	}
	if w.Pushes != 1 {
		t.Fatalf("pushes = %d, want 1", w.Pushes)
	}
	w.Files[rootfix.RepoRoot+"/.gitignore"] = "b\n"
	rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Repo()))
	if w.Pushes != 2 || w.Patterns[rootfix.RepoKey][0] != "b" {
		t.Fatalf("pushes = %d patterns = %q", w.Pushes, w.Patterns[rootfix.RepoKey])
	}
}

func TestSyncRefusedPushIsTolerated(t *testing.T) {
	w := rootfix.NewWorld()
	w.PushErr = ignore.RefusedError{Reason: "no grant"}
	syncer := w.Syncer()
	rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Repo()))
	w.PushErr = nil
	rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Repo()))
	if w.Pushes != 1 {
		t.Fatalf("refused push was recorded: pushes = %d", w.Pushes)
	}
}

type failureCase struct {
	Name  string
	setup func(*rootfix.World)
}

func (c failureCase) Run(t *testing.T) {
	w := rootfix.NewWorld()
	c.setup(w)
	if err := w.Syncer().Sync(rootfix.Space, rootfix.Repo()); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestSyncFailures(t *testing.T) {
	tests := []failureCase{
		{Name: "push error", setup: func(w *rootfix.World) { w.PushErr = errBoom }},
		{Name: "list error", setup: func(w *rootfix.World) {
			w.Files[rootfix.RepoRoot+"/.gitignore"] = rootfix.ManyLines(1001)
			w.ListErr = errBoom
		}},
		{Name: "badge error", setup: func(w *rootfix.World) {
			w.Files[rootfix.RepoRoot+"/.gitignore"] = rootfix.ManyLines(1001)
			w.Listing = rootfix.ManyLines(1001)
			w.BadgeErr = errBoom
		}},
		{Name: "unreadable directory", setup: func(w *rootfix.World) { w.ReadErr = errBoom }},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}

func TestSyncOverCapTwiceKeepsPreviousListAndFlagsRepoRow(t *testing.T) {
	w := rootfix.NewWorld()
	w.Files[rootfix.TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Tree()))
	w.Files[rootfix.TreeRoot+"/.gitignore"] = rootfix.ManyLines(1001)
	w.Listing = rootfix.ManyLines(1001)
	rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Tree()))
	if w.Patterns[rootfix.TreeKey][0] != "keep" {
		t.Fatalf("previous list lost: %q", w.Patterns[rootfix.TreeKey])
	}
	badge, found := w.Badges[rootfix.RepoKey]
	warned := badge.Icon == "warning" && badge.Tone == "negative"
	explained := badge.Tooltip != ""
	if !found {
		t.Fatal("no badge on the repo row")
	}
	if !warned || !explained {
		t.Fatalf("badge = %+v found = %v", badge, found)
	}
	w.Files[rootfix.TreeRoot+"/.gitignore"] = "fresh\n"
	rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Tree()))
	if _, found = w.Badges[rootfix.RepoKey]; found {
		t.Fatal("badge not cleared after the push succeeded")
	}
}

func TestSyncReturnToPushedListClearsBadge(t *testing.T) {
	w := rootfix.NewWorld()
	w.Files[rootfix.TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Tree()))
	w.Files[rootfix.TreeRoot+"/.gitignore"] = rootfix.ManyLines(1001)
	w.Listing = rootfix.ManyLines(1001)
	rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Tree()))
	if _, found := w.Badges[rootfix.RepoKey]; !found {
		t.Fatal("no badge after overflow")
	}
	w.Files[rootfix.TreeRoot+"/.gitignore"] = "keep\n"
	rootfix.RequireNoError(t, syncer.Sync(rootfix.Space, rootfix.Tree()))
	if _, found := w.Badges[rootfix.RepoKey]; found {
		t.Fatal("badge not cleared after returning to the pushed list")
	}
}
