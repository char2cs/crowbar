package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestCallValidate(t *testing.T) {
	tests := []struct {
		name    string
		call    scenario.Call
		wantErr error
	}{
		{name: "action", call: scenario.Call{Action: "thread.send"}},
		{name: "missing action", call: scenario.Call{}, wantErr: scenario.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.call.Validate(), tc.wantErr)
		})
	}
}
