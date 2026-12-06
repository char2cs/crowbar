package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestCompactValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "manual", action: script.Compact{Trigger: "manual", MS: 800}},
		{name: "negative", action: script.Compact{MS: -1}, wantErr: script.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
