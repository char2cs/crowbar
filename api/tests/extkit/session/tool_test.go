package session_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/stretchr/testify/require"
)

func TestCallTool(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	reply, err := sess.CallTool(ctx, session.ToolCall{
		Relay:     "r1",
		Server:    "crw_sample",
		Token:     "token",
		Name:      "get_scope",
		Arguments: map[string]string{"a": "b"},
	})
	require.NoError(t, err)
	require.JSONEq(t, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_scope","arguments":{"a":"b"}}}`, string(reply))
}
