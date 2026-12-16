package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestStopValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "status", action: script.Stop{Status: "completed"}},
		{name: "empty", action: script.Stop{}},
		{name: "after", action: script.Stop{After: []script.Step{{Kind: script.KindSleep, Action: &script.Sleep{}}}}},
		{name: "bad after", action: script.Stop{After: []script.Step{{Kind: script.KindDiff, Action: &script.Diff{}}}}, wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
