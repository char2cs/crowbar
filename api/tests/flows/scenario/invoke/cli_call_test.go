package invoke_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestCLICallValidate(t *testing.T) {
	tests := []struct {
		name    string
		call    invoke.CLICall
		wantErr error
	}{
		{name: "args", call: invoke.CLICall{Args: []string{"pair"}}},
		{name: "stdin and stderr", call: invoke.CLICall{Args: []string{"mcp"}, Stdin: "${fixture.in}", Stderr: "boom"}},
		{name: "no args", call: invoke.CLICall{}, wantErr: kind.ErrMissingField},
		{name: "negative exit", call: invoke.CLICall{Args: []string{"pair"}, Exit: -1}, wantErr: invoke.ErrNegativeExit},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.call.Validate(), tc.wantErr)
		})
	}
}
