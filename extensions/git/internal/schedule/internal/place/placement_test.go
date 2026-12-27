package place_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestAPlacementLooksUpThreadsThroughItsDeps(t *testing.T) {
	w := planner.New(planner.Worktree("feat", planner.Repo))
	w.Known["t1"] = chat.Thread{ID: "t1", Owned: "feat"}
	if err := handlerOf(w).ThreadOpened(planner.Space, "t1"); err != nil || len(w.Did) != 1 {
		t.Fatalf("did = %v, %v", w.Did, err)
	}
}
