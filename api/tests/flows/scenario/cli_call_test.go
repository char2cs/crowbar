package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestCLICallValidate(t *testing.T) {
	tests := []struct {
		name    string
		call    scenario.CLICall
		wantErr error
	}{
		{name: "args", call: scenario.CLICall{Args: []string{"pair"}}},
		{name: "stdin and stderr", call: scenario.CLICall{Args: []string{"mcp"}, Stdin: "${fixture.in}", Stderr: "boom"}},
		{name: "no args", call: scenario.CLICall{}, wantErr: scenario.ErrMissingField},
		{name: "negative exit", call: scenario.CLICall{Args: []string{"pair"}, Exit: -1}, wantErr: scenario.ErrNegativeExit},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.call.Validate(), tc.wantErr)
		})
	}
}
