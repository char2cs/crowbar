package pull_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
)

func TestSweepRePollsOnlyWorktreesWhoseChipShowsAnOpenPull(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"), worktree("b", "feat-b"), worktree("c", "feat-c"))
	w.threads.inFolder = map[string][]string{"a": {"t1", "t2"}, "b": {"t3"}, "c": {"t4"}}
	w.decorations.shown = map[string][]badge.Decoration{
		"t2": openPullChip(),
		"t3": mergedPullChip(),
		"t4": {{}},
	}
	w.forge.pulls["feat-a"] = &pr.PullRequest{Status: "merged"}
	if err := w.service().Timer(space, schedule.TimerPRSweep); err != nil {
		t.Fatalf("timer = %v", err)
	}
	if want := []string{"/wt/a@feat-a"}; !slices.Equal(w.forge.asked, want) {
		t.Fatalf("asked = %v, want %v", w.forge.asked, want)
	}
	if want := []pulled{{folder: "a", pull: pr.PullMerged}}; !slices.Equal(w.chips.pulls, want) {
		t.Fatalf("pulls = %v, want %v", w.chips.pulls, want)
	}
}

type sweepFailureCase struct {
	name  string
	setup func(*world)
}

func (tc sweepFailureCase) run(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	tc.setup(w)
	if err := w.service().Timer(space, schedule.TimerPRSweep); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}

func TestSweepReportsListingFailures(t *testing.T) {
	cases := []sweepFailureCase{
		{name: "folders", setup: func(w *world) { w.folders.listErr = errFault }},
		{name: "threads", setup: func(w *world) { w.threads.err = errFault }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func openPullChip() []badge.Decoration {
	return chipShowing("git-pull-request")
}

func mergedPullChip() []badge.Decoration {
	return chipShowing("git-merge")
}

func chipShowing(icon string) []badge.Decoration {
	action := "git.openReview"
	return []badge.Decoration{{Chip: &pr.Chip{Icon: &icon, Action: &action}}}
}
