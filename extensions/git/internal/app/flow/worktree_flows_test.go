package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
)

func TestNewWorktreeFlowsBuildsEveryService(t *testing.T) {
	s := newStack(t)
	flows := flow.NewWorktreeFlows(s.ports, s.core, flow.NewState(s.ports, s.core))
	tests := []struct {
		name  string
		bound bool
	}{
		{name: "branch import", bound: flows.Branchimport != nil},
		{name: "provision", bound: flows.Provision != nil},
		{name: "branch out", bound: flows.Branchout != nil},
		{name: "integrate", bound: flows.Integrate != nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.bound {
				t.Fatalf("%s service is not built", tc.name)
			}
		})
	}
}
