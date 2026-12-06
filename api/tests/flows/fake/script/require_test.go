package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestRequireHelpers(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "text present", action: script.Diff{Text: "+a"}},
		{name: "text missing", action: script.Diff{}, wantErr: script.ErrMissingField},
		{name: "count zero", action: script.Sleep{}},
		{name: "count negative", action: script.Sleep{MS: -2}, wantErr: script.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
