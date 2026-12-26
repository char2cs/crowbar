package push_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/push"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/ignorefile"
)

var errBoom = errors.New("boom")

func TestSyncPushesTheCurrentPatternsEveryTime(t *testing.T) {
	w := ignorefile.New()
	w.Files[ignorefile.RepoRoot+"/.gitignore"] = "a\n"
	syncer := w.Syncer()
	for range 2 {
		assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Repo()))
	}
	if w.Pushes != 2 {
		t.Fatalf("pushes = %d, want 2", w.Pushes)
	}
	w.Files[ignorefile.RepoRoot+"/.gitignore"] = "b\n"
	assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Repo()))
	if w.Pushes != 3 || w.Patterns[ignorefile.RepoKey][0] != "b" {
		t.Fatalf("pushes = %d patterns = %q", w.Pushes, w.Patterns[ignorefile.RepoKey])
	}
}

func TestSyncRefusedPushIsTolerated(t *testing.T) {
	w := ignorefile.New()
	w.PushErr = push.RefusedError{Reason: "no grant"}
	syncer := w.Syncer()
	assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Repo()))
	w.PushErr = nil
	assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Repo()))
	if w.Pushes != 1 {
		t.Fatalf("refused push was recorded: pushes = %d", w.Pushes)
	}
}

type failureCase struct {
	Name  string
	setup func(*ignorefile.World)
}

func (c failureCase) Run(t *testing.T) {
	w := ignorefile.New()
	c.setup(w)
	if err := w.Syncer().Sync(ignorefile.Space, ignorefile.Repo()); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestSyncFailures(t *testing.T) {
	tests := []failureCase{
		{Name: "push error", setup: func(w *ignorefile.World) { w.PushErr = errBoom }},
		{Name: "list error", setup: func(w *ignorefile.World) {
			w.Files[ignorefile.RepoRoot+"/.gitignore"] = ignorefile.ManyLines(1001)
			w.ListErr = errBoom
		}},
		{Name: "badge error", setup: func(w *ignorefile.World) {
			w.Files[ignorefile.RepoRoot+"/.gitignore"] = ignorefile.ManyLines(1001)
			w.Listing = ignorefile.ManyLines(1001)
			w.BadgeErr = errBoom
		}},
		{Name: "unreadable directory", setup: func(w *ignorefile.World) { w.ReadErr = errBoom }},
		{Name: "unreadable file", setup: func(w *ignorefile.World) { w.FileErr = errBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.Name, tc.Run)
	}
}

func TestSyncOverCapTwiceKeepsPreviousListAndFlagsRepoRow(t *testing.T) {
	w := ignorefile.New()
	w.Files[ignorefile.TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Tree()))
	w.Files[ignorefile.TreeRoot+"/.gitignore"] = ignorefile.ManyLines(1001)
	w.Listing = ignorefile.ManyLines(1001)
	assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Tree()))
	if w.Patterns[ignorefile.TreeKey][0] != "keep" {
		t.Fatalf("previous list lost: %q", w.Patterns[ignorefile.TreeKey])
	}
	badge, found := w.Badges[ignorefile.RepoKey]
	warned := badge.Icon == "warning" && badge.Tone == "negative"
	explained := badge.Tooltip != ""
	if !found {
		t.Fatal("no badge on the repo row")
	}
	if !warned || !explained {
		t.Fatalf("badge = %+v found = %v", badge, found)
	}
	w.Files[ignorefile.TreeRoot+"/.gitignore"] = "fresh\n"
	assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Tree()))
	if _, found = w.Badges[ignorefile.RepoKey]; found {
		t.Fatal("badge not cleared after the push succeeded")
	}
}

func TestSyncReturnToPushedListClearsBadge(t *testing.T) {
	w := ignorefile.New()
	w.Files[ignorefile.TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Tree()))
	w.Files[ignorefile.TreeRoot+"/.gitignore"] = ignorefile.ManyLines(1001)
	w.Listing = ignorefile.ManyLines(1001)
	assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Tree()))
	if _, found := w.Badges[ignorefile.RepoKey]; !found {
		t.Fatal("no badge after overflow")
	}
	w.Files[ignorefile.TreeRoot+"/.gitignore"] = "keep\n"
	assertion.RequireNoError(t, syncer.Sync(ignorefile.Space, ignorefile.Tree()))
	if _, found := w.Badges[ignorefile.RepoKey]; found {
		t.Fatal("badge not cleared after returning to the pushed list")
	}
}

func TestIgnorePatternsRefusedPushIsNotAnError(t *testing.T) {
	w := ignorefile.New()
	w.Files[ignorefile.TreeRoot+"/.gitignore"] = "a\n"
	w.PushErr = push.RefusedError{Reason: "outside fs grant"}
	assertion.RequireNoError(t, w.Syncer().Sync(ignorefile.Space, ignorefile.Tree()))
}
