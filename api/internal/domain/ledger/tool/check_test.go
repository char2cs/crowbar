package tool_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		body tool.Call
		ok   bool
	}{
		{"a pre call", tool.Call{ToolID: "t1", Phase: tool.Pre}, true},
		{"a post call", tool.Call{ToolID: "t1", Phase: tool.Post}, true},
		{"a failed call", tool.Call{ToolID: "t1", Phase: tool.Fail}, true},
		{"a call without its tool", tool.Call{Phase: tool.Pre}, false},
		{"a call in an unknown phase", tool.Call{ToolID: "t1", Phase: "mid"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(row.KindToolCall, "T1", "", tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, tool.Check(entry) == nil)
		})
	}
}
