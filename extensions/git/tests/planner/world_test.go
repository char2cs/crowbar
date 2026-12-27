package planner_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestAWorldRecordsWhatItIsAskedToDo(t *testing.T) {
	w := planner.New(planner.Worktree("feat", planner.Repo))
	w.Failures["fetch"] = planner.ErrFault
	deps := w.Deps()
	if err := deps.Git.Fetch("/wt/feat", "feat"); !errors.Is(err, planner.ErrFault) {
		t.Fatalf("fetch = %v", err)
	}
	if err := deps.Errands.Spread("fs.changed", planner.Space, nil); err != nil {
		t.Fatalf("spread = %v", err)
	}
	if want := []string{"fetch feat"}; !slices.Equal(w.Did, want) {
		t.Fatalf("did = %v, want %v", w.Did, want)
	}
}

func TestAnOutlineHoldsNothingGitWouldHaveToTell(t *testing.T) {
	folders, err := planner.New(planner.Worktree("feat", planner.Repo)).Deps().Folders.Outline(planner.Space)
	if err != nil || len(folders) != 2 {
		t.Fatalf("outline = %+v, %v", folders, err)
	}
	if folders[1].Branch != "" {
		t.Fatalf("branch = %q", folders[1].Branch)
	}
}
