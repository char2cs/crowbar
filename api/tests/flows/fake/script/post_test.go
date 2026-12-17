package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestPostValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "event", action: script.Post{Event: "telemetry"}},
		{name: "no event", action: script.Post{}, wantErr: script.ErrMissingField},
		{name: "expected reply", action: script.Post{Event: "telemetry", Reply: 422}},
		{name: "negative reply", action: script.Post{Event: "telemetry", Reply: -1}, wantErr: script.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
