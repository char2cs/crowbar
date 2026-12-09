package schedule_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestForgePollRePollsEveryWorktreeAndPushesItsPull(t *testing.T) {
	w := newWorld(
		schedule.Folder{Key: "repo:/repo", Kind: schedule.KindRepo, Path: "/repo", Branch: "main"},
		worktree("a", "feat-a"),
		worktree("b", "feat-b"),
		schedule.Folder{Key: "ph", Kind: schedule.KindWorktree, Branch: "later"},
	)
	w.forge.pulls["feat-a"] = &schedule.PullRequest{Status: "merged"}
	w.forge.pulls["feat-b"] = &schedule.PullRequest{Status: "bogus"}
	if err := w.service().Timer(space, schedule.TimerForgePoll); err != nil {
		t.Fatalf("timer = %v", err)
	}
	wantAsked := []string{"/wt/a@feat-a", "/wt/b@feat-b"}
	if !slices.Equal(w.forge.asked, wantAsked) {
		t.Fatalf("asked = %v, want %v", w.forge.asked, wantAsked)
	}
	wantPulls := []pulled{{folder: "a", pull: schedule.PullMerged}, {folder: "b", pull: schedule.PullNone}}
	if !slices.Equal(w.chips.pulls, wantPulls) {
		t.Fatalf("pulls = %v, want %v", w.chips.pulls, wantPulls)
	}
}

type pollFailureCase struct {
	name   string
	setup  func(*world)
	polled int
}

func (tc pollFailureCase) run(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"), worktree("b", "feat-b"))
	tc.setup(w)
	err := w.service().Timer(space, schedule.TimerForgePoll)
	if !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
	if len(w.forge.asked) != tc.polled {
		t.Fatalf("asked = %v", w.forge.asked)
	}
}

func TestForgePollKeepsGoingPastOneFailure(t *testing.T) {
	cases := []pollFailureCase{
		{name: "listing", setup: func(w *world) { w.folders.listErr = errFault }},
		{name: "forge", setup: func(w *world) { w.forge.err = errFault }, polled: 2},
		{name: "chips", setup: func(w *world) { w.chips.err = errFault }, polled: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
