package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestStepAsValidate(t *testing.T) {
	declared := []scenario.Surface{scenario.SurfaceAPI}
	tests := []struct {
		name    string
		step    scenario.Step
		wantErr error
	}{
		{name: "runner post", step: scenario.Step{As: scenario.AsRunner, Post: &scenario.Call{Action: "thread.runner.hook"}}},
		{name: "runner get", step: scenario.Step{As: scenario.AsRunner, Get: &scenario.Call{Action: "thread.runner.hook"}}},
		{name: "no identity", step: scenario.Step{Post: &scenario.Call{Action: "thread.send"}}},
		{name: "unknown identity", step: scenario.Step{As: "admin", Post: &scenario.Call{Action: "a"}}, wantErr: scenario.ErrUnknownAs},
		{name: "runner on a wait", step: scenario.Step{As: scenario.AsRunner, WaitFor: &scenario.WaitFor{Event: "x", Deadline: 1}}, wantErr: scenario.ErrAsNeedsAPI},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.step.Validate(declared), tc.wantErr)
		})
	}
}
