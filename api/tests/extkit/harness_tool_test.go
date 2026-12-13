package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestCallTool(t *testing.T) {
	ctx, session := openSession(t)
	reply, err := session.CallTool(ctx, extkit.HarnessToolCall{
		Relay:     "r1",
		Server:    "crw_sample",
		Token:     "token",
		Name:      "get_scope",
		Arguments: map[string]string{"a": "b"},
	})
	require.NoError(t, err)
	require.JSONEq(t, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_scope","arguments":{"a":"b"}}}`, string(reply))
}
