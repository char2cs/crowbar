package ignore_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/testutil"
)

var errBoom = errors.New("boom")

func TestSyncPushesOnlyWhenPatternsChanged(t *testing.T) {
	w := testutil.NewWorld()
	w.Files[testutil.RepoRoot+"/.gitignore"] = "a\n"
	syncer := w.Syncer()
	for range 2 {
		testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Repo()))
	}
	if w.Pushes != 1 {
		t.Fatalf("pushes = %d, want 1", w.Pushes)
	}
	w.Files[testutil.RepoRoot+"/.gitignore"] = "b\n"
	testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Repo()))
	if w.Pushes != 2 || w.Patterns[testutil.RepoKey][0] != "b" {
		t.Fatalf("pushes = %d patterns = %q", w.Pushes, w.Patterns[testutil.RepoKey])
	}
}

func TestSyncRefusedPushIsTolerated(t *testing.T) {
	w := testutil.NewWorld()
	w.PushErr = ignore.RefusedError{Reason: "no grant"}
	syncer := w.Syncer()
	testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Repo()))
	w.PushErr = nil
	testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Repo()))
	if w.Pushes != 1 {
		t.Fatalf("refused push was recorded: pushes = %d", w.Pushes)
	}
}

type failureCase struct {
	Name  string
	setup func(*testutil.World)
}

func (c failureCase) Run(t *testing.T) {
	w := testutil.NewWorld()
	c.setup(w)
	if err := w.Syncer().Sync(testutil.Space, testutil.Repo()); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestSyncFailures(t *testing.T) {
	tests := []failureCase{
		{Name: "push error", setup: func(w *testutil.World) { w.PushErr = errBoom }},
		{Name: "list error", setup: func(w *testutil.World) {
			w.Files[testutil.RepoRoot+"/.gitignore"] = testutil.ManyLines(1001)
			w.ListErr = errBoom
		}},
		{Name: "badge error", setup: func(w *testutil.World) {
			w.Files[testutil.RepoRoot+"/.gitignore"] = testutil.ManyLines(1001)
			w.Listing = testutil.ManyLines(1001)
			w.BadgeErr = errBoom
		}},
		{Name: "unreadable directory", setup: func(w *testutil.World) { w.ReadErr = errBoom }},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}

func TestSyncOverCapTwiceKeepsPreviousListAndFlagsRepoRow(t *testing.T) {
	w := testutil.NewWorld()
	w.Files[testutil.TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Tree()))
	w.Files[testutil.TreeRoot+"/.gitignore"] = testutil.ManyLines(1001)
	w.Listing = testutil.ManyLines(1001)
	testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Tree()))
	if w.Patterns[testutil.TreeKey][0] != "keep" {
		t.Fatalf("previous list lost: %q", w.Patterns[testutil.TreeKey])
	}
	badge, found := w.Badges[testutil.RepoKey]
	warned := badge.Icon == "warning" && badge.Tone == "negative"
	explained := badge.Tooltip != ""
	if !found {
		t.Fatal("no badge on the repo row")
	}
	if !warned || !explained {
		t.Fatalf("badge = %+v found = %v", badge, found)
	}
	w.Files[testutil.TreeRoot+"/.gitignore"] = "fresh\n"
	testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Tree()))
	if _, found = w.Badges[testutil.RepoKey]; found {
		t.Fatal("badge not cleared after the push succeeded")
	}
}

func TestSyncReturnToPushedListClearsBadge(t *testing.T) {
	w := testutil.NewWorld()
	w.Files[testutil.TreeRoot+"/.gitignore"] = "keep\n"
	syncer := w.Syncer()
	testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Tree()))
	w.Files[testutil.TreeRoot+"/.gitignore"] = testutil.ManyLines(1001)
	w.Listing = testutil.ManyLines(1001)
	testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Tree()))
	if _, found := w.Badges[testutil.RepoKey]; !found {
		t.Fatal("no badge after overflow")
	}
	w.Files[testutil.TreeRoot+"/.gitignore"] = "keep\n"
	testutil.RequireNoError(t, syncer.Sync(testutil.Space, testutil.Tree()))
	if _, found := w.Badges[testutil.RepoKey]; found {
		t.Fatal("badge not cleared after returning to the pushed list")
	}
}
