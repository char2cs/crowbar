package strategy_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type strategyCase struct {
	name  string
	fault error
	want  []string
}

func TestSetMergeStrategy(t *testing.T) {
	cases := []strategyCase{
		{name: "stores the strategy for the worktree", want: []string{"wt:a=rebase"}},
		{name: "reports a store failure", fault: rootfix.ErrBoom, want: []string{"wt:a=rebase"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc strategyCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Faults["set-strategy"] = tc.fault
	err := w.Service().SetMergeStrategy(rootfix.AKey, scope.StrategyRebase)
	if !errors.Is(err, tc.fault) {
		t.Fatalf("err = %v, want %v", err, tc.fault)
	}
	if !slices.Equal(w.Stored, tc.want) {
		t.Fatalf("stored = %v, want %v", w.Stored, tc.want)
	}
}
