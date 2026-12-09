package schedule_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func lockedRoot(
	key string,
	branch string,
) schedule.Folder {
	root := worktree(key, branch)
	root.Locked = true
	return root
}

func TestOriginSyncFetchesEveryRootWorktreeOnly(t *testing.T) {
	w := newWorld(
		lockedRoot("main", "main"),
		under(worktree("kid", "feat"), "main"),
		under(worktree("top", "feat-top"), "repo:/repo"),
	)
	if err := w.service().Timer(space, schedule.TimerOriginSync); err != nil {
		t.Fatalf("timer = %v", err)
	}
	if want := []string{"/wt/main@main", "/wt/top@feat-top"}; !slices.Equal(w.vcs.fetched, want) {
		t.Fatalf("fetched = %v, want %v", w.vcs.fetched, want)
	}
	if len(w.vcs.forwarded) != 0 {
		t.Fatalf("forwarded on a timer: %v", w.vcs.forwarded)
	}
}

func TestSpaceOpenedFastForwardsOnlyLockedIdleRoots(t *testing.T) {
	busy := lockedRoot("busy", "busy")
	busy.Busy = true
	w := newWorld(lockedRoot("main", "main"), worktree("free", "free"), busy)
	if err := w.service().SpaceOpened(space); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if want := []string{"/wt/main@origin/main"}; !slices.Equal(w.vcs.forwarded, want) {
		t.Fatalf("forwarded = %v, want %v", w.vcs.forwarded, want)
	}
	if len(w.vcs.fetched) != 3 {
		t.Fatalf("fetched = %v", w.vcs.fetched)
	}
}

type loggedCase struct {
	name  string
	setup func(*vcs)
	debug int
	warn  int
}

func (tc loggedCase) run(t *testing.T) {
	w := newWorld(lockedRoot("main", "main"))
	tc.setup(w.vcs)
	if err := w.service().SpaceOpened(space); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if len(w.logger.debug) != tc.debug || len(w.logger.warn) != tc.warn {
		t.Fatalf("debug=%v warn=%v", w.logger.debug, w.logger.warn)
	}
}

func TestOriginSyncLogsInsteadOfFailing(t *testing.T) {
	cases := []loggedCase{
		{name: "fetch fails", setup: func(v *vcs) { v.fetchErr = errFault }, debug: 1},
		{name: "dirty tree", setup: func(v *vcs) { v.forwardErr = schedule.DirtyTreeError{Cwd: "/wt/main"} }, debug: 1},
		{name: "other failure", setup: func(v *vcs) { v.forwardErr = errFault }, warn: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSpaceOpenedReportsAListingFailure(t *testing.T) {
	w := newWorld()
	w.folders.listErr = errFault
	if err := w.service().SpaceOpened(space); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}
