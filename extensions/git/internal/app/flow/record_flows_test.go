package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
)

type newRecordFlowsBuildsEveryServiceCase struct {
	name  string
	bound bool
}

func (tc newRecordFlowsBuildsEveryServiceCase) run(t *testing.T) {
	if !tc.bound {
		t.Fatalf("%s service is not built", tc.name)
	}
}

func TestNewRecordFlowsBuildsEveryService(t *testing.T) {
	s := newStack(t)
	flows := flow.NewRecordFlows(s.ports, s.core, flow.NewState(s.ports, s.core))
	tests := []newRecordFlowsBuildsEveryServiceCase{
		{name: "review", bound: flows.Review != nil},
		{name: "discard", bound: flows.Discard != nil},
		{name: "repo import", bound: flows.Repoimport != nil},
		{name: "schedule", bound: flows.Schedule != nil},
		{name: "migrate", bound: flows.Migrate != nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
