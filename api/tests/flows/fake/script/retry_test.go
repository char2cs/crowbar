package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestRetryValidate(t *testing.T) {
	ask := &script.Ask{Message: "Allow?"}
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "an ask with a tool", action: script.Retry{Tool: script.Tool{Name: "Bash", Ask: ask}}},
		{name: "no ask", action: script.Retry{Tool: script.Tool{Name: "Bash"}}, wantErr: script.ErrMissingField},
		{name: "no tool name", action: script.Retry{Tool: script.Tool{Ask: ask}}, wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
