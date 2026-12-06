package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestRepeatValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "times", action: script.Repeat{Times: 2, Steps: []script.Step{{Kind: script.KindSleep, Action: &script.Sleep{}}}}},
		{name: "negative", action: script.Repeat{Times: -1}, wantErr: script.ErrNegativeCount},
		{name: "bad inner", action: script.Repeat{Steps: []script.Step{{Kind: script.KindDiff, Action: &script.Diff{}}}}, wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
