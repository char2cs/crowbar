package origin_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/origin"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/seat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func syncerOf(w *planner.World) origin.Syncer {
	return origin.New(w.Deps(), seat.New(w, w))
}

func locked(
	key string,
	parent string,
) row.Folder {
	folder := planner.Worktree(key, parent)
	folder.Locked = true
	return folder
}

func TestCatchUpAllHandsOverEveryLockedRootAndFetchesNothingItself(t *testing.T) {
	w := planner.New(locked("dev", planner.Repo), locked("feat", "dev"), locked("main-2", planner.Repo), planner.Worktree("idea", planner.Repo))
	if err := syncerOf(w).CatchUpAll(planner.Space); err != nil {
		t.Fatalf("catch up: %v", err)
	}
	if want := []string{"spread timer:origin-sync dev,main-2"}; !slices.Equal(w.Did, want) {
		t.Fatalf("did = %v, want %v", w.Did, want)
	}
}

type catchUpCase struct {
	name   string
	change func(folder *row.Folder)
	did    []string
}

func (tc catchUpCase) run(t *testing.T) {
	root := planner.Worktree("dev", planner.Repo)
	tc.change(&root)
	w := planner.New(root)
	if err := syncerOf(w).CatchUp(planner.Space, "dev"); err != nil || !slices.Equal(w.Did, tc.did) {
		t.Fatalf("did = %v, %v, want %v", w.Did, err, tc.did)
	}
}

func TestCatchUpFastForwardsOnlyAnIdleLockedRoot(t *testing.T) {
	cases := []catchUpCase{
		{name: "locked", change: func(f *row.Folder) { f.Locked = true }, did: []string{"fetch dev", "forward origin/dev"}},
		{name: "unlocked", change: func(*row.Folder) {}, did: []string{"fetch dev"}},
		{name: "busy", change: func(f *row.Folder) { f.Locked, f.Busy = true, true }, did: []string{"fetch dev"}},
		{name: "detached", change: func(f *row.Folder) { f.Locked, f.Branch = true, "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFollowFetchesTheRootTheOpenThreadIsBasedOn(t *testing.T) {
	w := planner.New(planner.Worktree("dev", planner.Repo), planner.Worktree("feat", "dev"), planner.Worktree("fix", "feat"))
	w.Known["t1"] = chat.Thread{ID: "t1", Owned: "fix"}
	w.Known["t2"] = chat.Thread{ID: "t2"}
	for _, thread := range []string{"t1", "t2"} {
		if err := syncerOf(w).Follow(planner.Space, thread); err != nil {
			t.Fatalf("follow %s: %v", thread, err)
		}
	}
	if want := []string{"fetch dev"}; !slices.Equal(w.Did, want) {
		t.Fatalf("did = %v, want %v", w.Did, want)
	}
}

func TestARemoteThatFailsIsLoggedNotReported(t *testing.T) {
	cases := map[string]map[string]error{
		"debug schedule: fetch dev: fault":                                           {"fetch": planner.ErrFault},
		"debug schedule: locked root has local changes; leaving it where it is: dev": {"forward": remote.DirtyTreeError{Cwd: "/wt/dev"}},
		"warn schedule: could not fast-forward locked root dev: fault":               {"forward": planner.ErrFault},
	}
	for want, failures := range cases {
		root := planner.Worktree("dev", planner.Repo)
		root.Locked = true
		w := planner.New(root)
		w.Failures = failures
		err := syncerOf(w).CatchUp(planner.Space, "dev")
		if err != nil || strings.Join(w.Logged, "|") != want {
			t.Fatalf("logged = %v, %v, want %s", w.Logged, err, want)
		}
	}
}

func TestSyncingReportsWhatItCannotReadOrHandOver(t *testing.T) {
	cases := map[string]func(origin.Syncer) error{
		"outline": func(s origin.Syncer) error { return s.CatchUpAll(planner.Space) },
		"spread":  func(s origin.Syncer) error { return s.CatchUpAll(planner.Space) },
		"near":    func(s origin.Syncer) error { return s.CatchUp(planner.Space, "dev") },
		"thread":  func(s origin.Syncer) error { return s.Follow(planner.Space, "t1") },
	}
	for name, call := range cases {
		w := planner.New(locked("dev", planner.Repo))
		w.Failures[name] = planner.ErrFault
		if err := call(syncerOf(w)); !errors.Is(err, planner.ErrFault) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
}
