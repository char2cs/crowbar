package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestMCP(t *testing.T) {
	hidden := false
	tests := []struct {
		name      string
		call      script.MCP
		wantShown bool
		wantErr   error
	}{
		{name: "default", call: script.MCP{Tool: "browser_open"}, wantShown: true},
		{name: "hidden", call: script.MCP{Tool: "browser_open", Show: &hidden}},
		{name: "no tool", call: script.MCP{}, wantShown: true, wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.wantShown, tc.call.Shown())
			require.ErrorIs(t, tc.call.Validate(), tc.wantErr)
		})
	}
}
