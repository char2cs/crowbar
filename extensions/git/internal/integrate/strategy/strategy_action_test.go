package strategy_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
)

type strategyActionCase struct {
	name   string
	values string
	fault  bool
	Kind   problem.ErrorKind
	Stored []string
}

func (tc strategyActionCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	if tc.fault {
		w.Faults["set-strategy"] = rootfix.ErrBoom
	}
	result, err := rootfix.Invoke(t, w, "git.set-merge-strategy", invocation.Call{FolderKey: rootfix.AKey}, tc.values)
	if tc.Kind != "" {
		rootfix.RequireKind(t, err, tc.Kind)
		return
	}
	if tc.fault {
		rootfix.RequireKind(t, err, problem.KindFailed)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !slices.Equal(tc.Stored, w.Stored) {
		t.Fatalf("stored = %v, want %v", w.Stored, tc.Stored)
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
