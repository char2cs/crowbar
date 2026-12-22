package push_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/push"
)

var errBoom = errors.New("boom")

func TestSyncPushesOnlyWhenPatternsChanged(t *testing.T) {
	w := New()
	w.Files[RepoRoot+"/.gitignore"] = "a\n"
	syncer := w.Syncer()
	for range 2 {
		RequireNoError(t, syncer.Sync(Space, Repo()))
	}
	if w.Pushes != 1 {
		t.Fatalf("pushes = %d, want 1", w.Pushes)
	}
	w.Files[RepoRoot+"/.gitignore"] = "b\n"
	RequireNoError(t, syncer.Sync(Space, Repo()))
	if w.Pushes != 2 || w.Patterns[RepoKey][0] != "b" {
		t.Fatalf("pushes = %d patterns = %q", w.Pushes, w.Patterns[RepoKey])
	}
}

func TestSyncRefusedPushIsTolerated(t *testing.T) {
	w := New()
	w.PushErr = push.RefusedError{Reason: "no grant"}
	syncer := w.Syncer()
	RequireNoError(t, syncer.Sync(Space, Repo()))
	w.PushErr = nil
	RequireNoError(t, syncer.Sync(Space, Repo()))
	if w.Pushes != 1 {
		t.Fatalf("refused push was recorded: pushes = %d", w.Pushes)
	}
}

type failureCase struct {
	Name  string
	setup func(*World)
}

func (c failureCase) Run(t *testing.T) {
	w := New()
	c.setup(w)
	if err := w.Syncer().Sync(Space, Repo()); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestSyncFailures(t *testing.T) {
	tests := []failureCase{
		{Name: "push error", setup: func(w *World) { w.PushErr = errBoom }},
		{Name: "list error", setup: func(w *World) {
			w.Files[RepoRoot+"/.gitignore"] = ManyLines(1001)
			w.ListErr = errBoom
		}},
		{Name: "badge error", setup: func(w *World) {
			w.Files[RepoRoot+"/.gitignore"] = ManyLines(1001)
			w.Listing = ManyLines(1001)
			w.BadgeErr = errBoom
		}},
		{Name: "unreadable directory", setup: func(w *World) { w.ReadErr = errBoom }},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}

func TestSyncOverCapTwiceKeepsPreviousListAndFlagsRepoRow(t *testing.T) {
	w := New()
	w.Files[TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	RequireNoError(t, syncer.Sync(Space, Tree()))
	w.Files[TreeRoot+"/.gitignore"] = ManyLines(1001)
	w.Listing = ManyLines(1001)
	RequireNoError(t, syncer.Sync(Space, Tree()))
	if w.Patterns[TreeKey][0] != "keep" {
		t.Fatalf("previous list lost: %q", w.Patterns[TreeKey])
	}
	badge, found := w.Badges[RepoKey]
	warned := badge.Icon == "warning" && badge.Tone == "negative"
	explained := badge.Tooltip != ""
	if !found {
		t.Fatal("no badge on the repo row")
	}
	if !warned || !explained {
		t.Fatalf("badge = %+v found = %v", badge, found)
	}
	w.Files[TreeRoot+"/.gitignore"] = "fresh\n"
	RequireNoError(t, syncer.Sync(Space, Tree()))
	if _, found = w.Badges[RepoKey]; found {
		t.Fatal("badge not cleared after the push succeeded")
	}
}

func TestSyncReturnToPushedListClearsBadge(t *testing.T) {
	w := New()
	w.Files[TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	RequireNoError(t, syncer.Sync(Space, Tree()))
	w.Files[TreeRoot+"/.gitignore"] = ManyLines(1001)
	w.Listing = ManyLines(1001)
	RequireNoError(t, syncer.Sync(Space, Tree()))
	if _, found := w.Badges[RepoKey]; !found {
		t.Fatal("no badge after overflow")
	}
	w.Files[TreeRoot+"/.gitignore"] = "keep\n"
	RequireNoError(t, syncer.Sync(Space, Tree()))
	if _, found := w.Badges[RepoKey]; found {
		t.Fatal("badge not cleared after returning to the pushed list")
	}
}
