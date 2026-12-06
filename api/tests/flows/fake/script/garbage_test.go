package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestGarbageValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "raw", action: script.Garbage{Event: "tool_post", Raw: "{oops"}},
		{name: "no event", action: script.Garbage{Raw: "x"}, wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
