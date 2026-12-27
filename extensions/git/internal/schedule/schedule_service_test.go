package schedule_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestOpeningASpaceOnlyHandsWorkOver(t *testing.T) {
	dev := planner.Worktree("dev", planner.Repo)
	dev.Locked = true
	w := planner.New(dev, planner.Worktree("feat", "dev"))
	if err := schedule.New(w.Deps()).SpaceOpened(planner.Space); err != nil {
		t.Fatalf("opened: %v", err)
	}
	if want := []string{"spread timer:origin-sync dev", "spread timer:pr-sweep repo"}; !slices.Equal(w.Did, want) {
		t.Fatalf("did = %v, want %v", w.Did, want)
	}
}
