package push_test

import (
	"errors"
	"testing"

	fault "github.com/char2cs/crowbar/extensions/git/internal/ignore/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fake/world"
)

var errBoom = errors.New("boom")

func TestSyncPushesOnlyWhenPatternsChanged(t *testing.T) {
	w := world.New()
	w.Files[world.RepoRoot+"/.gitignore"] = "a\n"
	syncer := w.Syncer()
	for range 2 {
		world.RequireNoError(t, syncer.Sync(world.Space, world.Repo()))
	}
	if w.Pushes != 1 {
		t.Fatalf("pushes = %d, want 1", w.Pushes)
	}
	w.Files[world.RepoRoot+"/.gitignore"] = "b\n"
	world.RequireNoError(t, syncer.Sync(world.Space, world.Repo()))
	if w.Pushes != 2 || w.Patterns[world.RepoKey][0] != "b" {
		t.Fatalf("pushes = %d patterns = %q", w.Pushes, w.Patterns[world.RepoKey])
	}
}

func TestSyncRefusedPushIsTolerated(t *testing.T) {
	w := world.New()
	w.PushErr = fault.RefusedError{Reason: "no grant"}
	syncer := w.Syncer()
	world.RequireNoError(t, syncer.Sync(world.Space, world.Repo()))
	w.PushErr = nil
	world.RequireNoError(t, syncer.Sync(world.Space, world.Repo()))
	if w.Pushes != 1 {
		t.Fatalf("refused push was recorded: pushes = %d", w.Pushes)
	}
}

type failureCase struct {
	Name  string
	setup func(*world.World)
}

func (c failureCase) Run(t *testing.T) {
	w := world.New()
	c.setup(w)
	if err := w.Syncer().Sync(world.Space, world.Repo()); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestSyncFailures(t *testing.T) {
	tests := []failureCase{
		{Name: "push error", setup: func(w *world.World) { w.PushErr = errBoom }},
		{Name: "list error", setup: func(w *world.World) {
			w.Files[world.RepoRoot+"/.gitignore"] = world.ManyLines(1001)
			w.ListErr = errBoom
		}},
		{Name: "badge error", setup: func(w *world.World) {
			w.Files[world.RepoRoot+"/.gitignore"] = world.ManyLines(1001)
			w.Listing = world.ManyLines(1001)
			w.BadgeErr = errBoom
		}},
		{Name: "unreadable directory", setup: func(w *world.World) { w.ReadErr = errBoom }},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}

func TestSyncOverCapTwiceKeepsPreviousListAndFlagsRepoRow(t *testing.T) {
	w := world.New()
	w.Files[world.TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	world.RequireNoError(t, syncer.Sync(world.Space, world.Tree()))
	w.Files[world.TreeRoot+"/.gitignore"] = world.ManyLines(1001)
	w.Listing = world.ManyLines(1001)
	world.RequireNoError(t, syncer.Sync(world.Space, world.Tree()))
	if w.Patterns[world.TreeKey][0] != "keep" {
		t.Fatalf("previous list lost: %q", w.Patterns[world.TreeKey])
	}
	badge, found := w.Badges[world.RepoKey]
	warned := badge.Icon == "warning" && badge.Tone == "negative"
	explained := badge.Tooltip != ""
	if !found {
		t.Fatal("no badge on the repo row")
	}
	if !warned || !explained {
		t.Fatalf("badge = %+v found = %v", badge, found)
	}
	w.Files[world.TreeRoot+"/.gitignore"] = "fresh\n"
	world.RequireNoError(t, syncer.Sync(world.Space, world.Tree()))
	if _, found = w.Badges[world.RepoKey]; found {
		t.Fatal("badge not cleared after the push succeeded")
	}
}

func TestSyncReturnToPushedListClearsBadge(t *testing.T) {
	w := world.New()
	w.Files[world.TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	world.RequireNoError(t, syncer.Sync(world.Space, world.Tree()))
	w.Files[world.TreeRoot+"/.gitignore"] = world.ManyLines(1001)
	w.Listing = world.ManyLines(1001)
	world.RequireNoError(t, syncer.Sync(world.Space, world.Tree()))
	if _, found := w.Badges[world.RepoKey]; !found {
		t.Fatal("no badge after overflow")
	}
	w.Files[world.TreeRoot+"/.gitignore"] = "keep\n"
	world.RequireNoError(t, syncer.Sync(world.Space, world.Tree()))
	if _, found := w.Badges[world.RepoKey]; found {
		t.Fatal("badge not cleared after returning to the pushed list")
	}
}
