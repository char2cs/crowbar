package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestSubagentValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "steps", action: script.Subagent{ID: "a", Steps: []script.Step{{Kind: script.KindSleep, Action: &script.Sleep{}}}}},
		{name: "bad inner", action: script.Subagent{Steps: []script.Step{{Kind: script.KindDiff, Action: &script.Diff{}}}}, wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
