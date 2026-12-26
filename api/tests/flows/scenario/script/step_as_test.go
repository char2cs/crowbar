package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

func TestStepAsValidate(t *testing.T) {
	declared := []kind.Surface{kind.SurfaceAPI}
	tests := []struct {
		name    string
		step    script.Step
		wantErr error
	}{
		{name: "runner post", step: script.Step{As: script.AsRunner, Post: &invoke.Call{Action: "thread.runner.hook"}}},
		{name: "runner get", step: script.Step{As: script.AsRunner, Get: &invoke.Call{Action: "thread.runner.hook"}}},
		{name: "no identity", step: script.Step{Post: &invoke.Call{Action: "thread.send"}}},
		{name: "unknown identity", step: script.Step{As: "admin", Post: &invoke.Call{Action: "a"}}, wantErr: script.ErrUnknownAs},
		{name: "runner on a wait", step: script.Step{As: script.AsRunner, WaitFor: &invoke.WaitFor{Event: "x", Deadline: 1}}, wantErr: script.ErrAsNeedsAPI},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.step.Validate(declared), tc.wantErr)
		})
	}
}
