package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestDraftValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "text", action: script.Draft{Text: "half a prompt"}},
		{name: "empty", action: script.Draft{}, wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
