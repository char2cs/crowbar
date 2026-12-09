package schedule_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type chipCase struct {
	name   string
	chip   *schedule.Chip
	polled bool
}

func (tc chipCase) run(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.threads.inFolder["a"] = []string{"t1"}
	w.decorations.shown["t1"] = []schedule.Decoration{{Chip: tc.chip}}
	if err := w.service().Timer(space, schedule.TimerPRSweep); err != nil {
		t.Fatalf("timer = %v", err)
	}
	if got := len(w.forge.asked) == 1; got != tc.polled {
		t.Fatalf("polled = %v, want %v", got, tc.polled)
	}
}

func TestOnlyTheReviewChipWithThePullIconShowsAnOpenPull(t *testing.T) {
	icon, merged, action, other := "git-pull-request", "git-merge", "git.openReview", "git.other"
	cases := []chipCase{
		{name: "review chip with pull icon", chip: &schedule.Chip{Icon: &icon, Action: &action}, polled: true},
		{name: "merged icon", chip: &schedule.Chip{Icon: &merged, Action: &action}},
		{name: "other action", chip: &schedule.Chip{Icon: &icon, Action: &other}},
		{name: "no action", chip: &schedule.Chip{Icon: &icon}},
		{name: "no icon", chip: &schedule.Chip{Action: &action}},
		{name: "no chip"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
