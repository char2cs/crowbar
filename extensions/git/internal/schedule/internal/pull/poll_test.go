package pull_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

func TestPollPushesNoPullWhenTheBranchHasNone(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	if err := w.service().Timer(space, schedule.TimerForgePoll); err != nil {
		t.Fatalf("timer = %v", err)
	}
	if len(w.chips.pulls) != 1 || w.chips.pulls[0].pull != pr.PullNone {
		t.Fatalf("pulls = %v", w.chips.pulls)
	}
}

func TestPollWrapsTheForgeFailureWithTheFolder(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.forge.err = errFault
	err := w.service().Timer(space, schedule.TimerForgePoll)
	if !errors.Is(err, errFault) || len(w.chips.pulls) != 0 {
		t.Fatalf("err = %v, pulls = %v", err, w.chips.pulls)
	}
}

type protectFaultCase struct {
	name     string
	unlocked bool
	adopted  []reparent
}

func (tc protectFaultCase) run(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"), worktree("base", "base"))
	w.forge.pulls["feat-a"] = &pr.PullRequest{Status: "open", Base: "base"}
	w.forge.protected = map[string]bool{"feat-a": true}
	w.protector.unlocked = tc.unlocked
	w.protector.failure = errFault
	err := w.service().Timer(space, schedule.TimerForgePoll)
	want := []pulled{{folder: "a", pull: pr.PullOpen}, {folder: "base", pull: pr.PullNone}}
	if !errors.Is(err, errFault) || !slices.Equal(w.chips.pulls, want) {
		t.Fatalf("err = %v, pulls = %v", err, w.chips.pulls)
	}
	if !slices.Equal(w.folders.reparented, tc.adopted) {
		t.Fatalf("reparented = %v, want %v", w.folders.reparented, tc.adopted)
	}
}

func TestPollGoesOnWhenProtectingFails(t *testing.T) {
	cases := []protectFaultCase{
		{name: "locked before the decoration failed"},
		{name: "not locked", unlocked: true, adopted: []reparent{{key: "a", parent: "base"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
