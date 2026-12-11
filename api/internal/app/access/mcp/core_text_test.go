package mcp_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
)

func TestText_RendersTurnsIndentedAndCapped(t *testing.T) {
	r := newCoreRig(nil)
	body := strings.Repeat("x", 800) + strings.Repeat("y", 42)
	r.logs.turns = []mcp.CoreChatTurn{
		{Speaker: "assistant (claude)", Body: "line one\r\nline two"},
		{Speaker: "user", Body: body},
	}

	text, err := r.call("get_chat_log", `{"chatId":"other"}`)

	require.NoError(t, err)
	require.Contains(t, text, "assistant (claude): line one\n  line two\n\n")
	require.Contains(t, text, "user: "+strings.Repeat("x", 800)+"… [shortened; 42 characters not shown]\n\n")
	require.NotContains(t, text, "y")
}
