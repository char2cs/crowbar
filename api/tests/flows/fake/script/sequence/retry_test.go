package sequence_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"

	"github.com/stretchr/testify/require"
)

func TestRetryValidate(t *testing.T) {
	ask := &inquiry.Ask{Message: "Allow?"}
	tests := []struct {
		name    string
		action  contract.Action
		wantErr error
	}{
		{name: "an ask with a tool", action: sequence.Retry{Tool: toolcall.Tool{Name: "Bash", Ask: ask}}},
		{name: "no ask", action: sequence.Retry{Tool: toolcall.Tool{Name: "Bash"}}, wantErr: contract.ErrMissingField},
		{name: "no tool name", action: sequence.Retry{Tool: toolcall.Tool{Ask: ask}}, wantErr: contract.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
