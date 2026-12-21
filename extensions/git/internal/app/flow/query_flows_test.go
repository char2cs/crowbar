package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
)

type newQueryFlowsSharesTheSessionCase struct {
	name  string
	bound bool
}

func (tc newQueryFlowsSharesTheSessionCase) run(t *testing.T) {
	if !tc.bound {
		t.Fatalf("%s is not wired", tc.name)
	}
}

func TestNewQueryFlowsSharesTheSession(t *testing.T) {
	s := newStack(t)
	state := flow.NewState(s.ports, s.core)
	queries := flow.NewQueryFlows(
		s.ports,
		s.core,
		state,
		s.calls,
		flow.NewWorktreeFlows(s.ports, s.core, state),
		flow.NewRecordFlows(s.ports, s.core, state),
	)
	tests := []newQueryFlowsSharesTheSessionCase{
		{name: "change", bound: queries.Change != nil},
		{name: "tool", bound: queries.Tool != nil},
		{name: "identities", bound: queries.Identities != nil},
		{name: "refs session", bound: queries.Refs.Calls == s.calls},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
