package integrate_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type strategyCase struct {
	name  string
	fault error
	want  []string
}

func TestSetMergeStrategy(t *testing.T) {
	cases := []strategyCase{
		{name: "stores the strategy for the worktree", want: []string{"wt:a=rebase"}},
		{name: "reports a store failure", fault: errBoom, want: []string{"wt:a=rebase"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc strategyCase) run(t *testing.T) {
	w := newWorld()
	w.faults["set-strategy"] = tc.fault
	err := w.service().SetMergeStrategy(aKey, lock.StrategyRebase)
	if !errors.Is(err, tc.fault) {
		t.Fatalf("err = %v, want %v", err, tc.fault)
	}
	if !slices.Equal(w.stored, tc.want) {
		t.Fatalf("stored = %v, want %v", w.stored, tc.want)
	}
}
