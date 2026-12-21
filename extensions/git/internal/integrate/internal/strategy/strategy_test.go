package strategy_test

import (
	"errors"
	"slices"
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
)

type strategyCase struct {
	name  string
	fault error
	want  []string
}

func TestSetMergeStrategy(t *testing.T) {
	cases := []strategyCase{
		{name: "stores the strategy for the worktree", want: []string{"wt:a=rebase"}},
		{name: "reports a store failure", fault: fake.ErrBoom, want: []string{"wt:a=rebase"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc strategyCase) run(t *testing.T) {
	w := fake.NewWorld()
	w.Fail("set-strategy", tc.fault)
	err := w.Strategist().SetMergeStrategy(fake.AKey, scope.StrategyRebase)
	if !errors.Is(err, tc.fault) {
		t.Fatalf("err = %v, want %v", err, tc.fault)
	}
	if !slices.Equal(w.Stored(), tc.want) {
		t.Fatalf("stored = %v, want %v", w.Stored(), tc.want)
	}
}
