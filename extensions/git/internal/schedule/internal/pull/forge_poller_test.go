package pull_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestAPollerListsFoldersThroughItsDeps(t *testing.T) {
	w := planner.New()
	if err := pull.New(w.Deps()).SweepAll(planner.Space); err != nil || len(w.Did) != 1 {
		t.Fatalf("did = %v, %v", w.Did, err)
	}
}
