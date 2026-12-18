package toolcall_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"

	"github.com/stretchr/testify/require"
)

func TestMCP(t *testing.T) {
	hidden := false
	tests := []struct {
		name      string
		call      toolcall.MCP
		wantShown bool
		wantErr   error
	}{
		{name: "default", call: toolcall.MCP{Tool: "browser_open"}, wantShown: true},
		{name: "hidden", call: toolcall.MCP{Tool: "browser_open", Show: &hidden}},
		{name: "no tool", call: toolcall.MCP{}, wantShown: true, wantErr: contract.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.wantShown, tc.call.Shown())
			require.ErrorIs(t, tc.call.Validate(), tc.wantErr)
		})
	}
}
