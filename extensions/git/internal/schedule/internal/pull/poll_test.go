package pull_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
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
