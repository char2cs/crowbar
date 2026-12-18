package sequence_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"

	"github.com/stretchr/testify/require"
)

func TestStopValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  contract.Action
		wantErr error
	}{
		{name: "status", action: sequence.Stop{Status: "completed"}},
		{name: "empty", action: sequence.Stop{}},
		{name: "after", action: sequence.Stop{After: []sequence.Step{{Kind: stepkind.KindSleep, Action: &disrupt.Sleep{}}}}},
		{name: "bad after", action: sequence.Stop{After: []sequence.Step{{Kind: stepkind.KindDiff, Action: &utter.Diff{}}}}, wantErr: contract.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
