package protocol_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/protocol"
)

func toolList(n int) (tools []protocol.Tool) {
	for i := range n {
		tools = append(tools, protocol.Tool{Name: fmt.Sprintf("t%d", i)})
	}
	return tools
}

func TestPage(t *testing.T) {
	cases := []struct {
		name    string
		total   int
		cursor  string
		wantLen int
		next    string
	}{
		{name: "empty set", total: 0, wantLen: 0},
		{name: "fits one page", total: 3, wantLen: 3},
		{name: "exactly one page", total: protocol.PageSize, wantLen: protocol.PageSize},
		{name: "first of two pages", total: protocol.PageSize + 2, wantLen: protocol.PageSize, next: "50"},
		{name: "second page", total: protocol.PageSize + 2, cursor: "50", wantLen: 2},
		{name: "cursor at the end", total: 3, cursor: "3", wantLen: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := protocol.Page(toolList(tc.total), tc.cursor)
			require.NoError(t, err)
			require.NotNil(t, got.Tools)
			require.Len(t, got.Tools, tc.wantLen)
			require.Equal(t, tc.next, got.NextCursor)
		})
	}
}

func TestPage_RejectsABadCursor(t *testing.T) {
	for _, cursor := range []string{"4", "-1", "abc"} {
		t.Run(cursor, func(t *testing.T) {
			_, err := protocol.Page(toolList(3), cursor)
			require.Error(t, err)
		})
	}
}
