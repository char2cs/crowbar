package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
)

func TestNewRecordFlowsBuildsEveryService(t *testing.T) {
	s := newStack(t)
	flows := flow.NewRecordFlows(s.ports, s.core, flow.NewState(s.ports, s.core))
	tests := []struct {
		name  string
		bound bool
	}{
		{name: "review", bound: flows.Review != nil},
		{name: "discard", bound: flows.Discard != nil},
		{name: "repo import", bound: flows.Repoimport != nil},
		{name: "schedule", bound: flows.Schedule != nil},
		{name: "migrate", bound: flows.Migrate != nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.bound {
				t.Fatalf("%s service is not built", tc.name)
			}
		})
	}
}
