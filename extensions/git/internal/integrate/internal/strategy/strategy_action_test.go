package strategy_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
)

type strategyActionCase struct {
	name   string
	values string
	fault  bool
	Kind   problem.ErrorKind
	Stored []string
}

func (tc strategyActionCase) run(t *testing.T) {
	w := integration.NewWorld()
	if tc.fault {
		w.Fail("set-strategy", integration.ErrBoom)
	}
	result, err := integration.Invoke(t, w, "git.set-merge-strategy", invocation.Call{FolderKey: integration.AKey}, tc.values)
	if tc.Kind != "" {
		integration.RequireKind(t, err, tc.Kind)
		return
	}
	if tc.fault {
		integration.RequireKind(t, err, problem.KindFailed)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !slices.Equal(tc.Stored, w.Stored()) {
		t.Fatalf("stored = %v, want %v", w.Stored(), tc.Stored)
	}
}

func TestStrategyAction(t *testing.T) {
	cases := []strategyActionCase{
		{name: "stores the strategy for the folder", values: `{"workspace":"f1","strategy":"squash"}`, Stored: []string{"wt:a=squash"}},
		{name: "a failed store", values: `{"strategy":"squash"}`, fault: true},
		{name: "malformed values", values: `x`, Kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
