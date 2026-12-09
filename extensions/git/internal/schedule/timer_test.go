package schedule_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type timerCase struct {
	id      string
	fetched int
	polled  int
}

func (tc timerCase) run(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	if err := w.service().Timer(space, tc.id); err != nil {
		t.Fatalf("timer = %v", err)
	}
	if len(w.vcs.fetched) != tc.fetched || len(w.forge.asked) != tc.polled {
		t.Fatalf("fetched=%v polled=%v", w.vcs.fetched, w.forge.asked)
	}
}

func TestTimerRoutesEachIDToItsJob(t *testing.T) {
	cases := []timerCase{
		{id: schedule.TimerForgePoll, polled: 1},
		{id: schedule.TimerOriginSync, fetched: 1},
		{id: schedule.TimerPRSweep},
	}
	for _, tc := range cases {
		t.Run(tc.id, tc.run)
	}
}

func TestTimerRefusesAnUnknownID(t *testing.T) {
	err := newWorld().service().Timer(space, "nightly")
	var unknown schedule.UnknownTimerError
	if !errors.As(err, &unknown) || unknown.ID != "nightly" {
		t.Fatalf("err = %v", err)
	}
}
