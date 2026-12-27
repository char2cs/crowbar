package origin_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestASyncerListsFoldersThroughItsDeps(t *testing.T) {
	w := planner.New(locked("dev", planner.Repo))
	if err := syncerOf(w).CatchUpAll(planner.Space); err != nil || len(w.Did) != 1 {
		t.Fatalf("did = %v, %v", w.Did, err)
	}
}
