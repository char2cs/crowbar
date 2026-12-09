package protocol_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func serveReply(
	t *testing.T,
	errorBody map[string]any,
) *protocol.JSONRPCConn {
	t.Helper()
	return serveStdio(t, func(peer *testutil.LinePeer) {
		req, err := readJSONRPCRequest(peer)
		if !assert.NoError(t, err) {
			return
		}
		assert.NoError(t, peer.WriteJSON(map[string]any{"id": req.ID, "error": errorBody}))
	})
}

func TestJSONRPCCallError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  protocol.JSONRPCCallError
		want string
	}{
		{
			name: "without detail",
			err:  protocol.JSONRPCCallError{Method: "thread/start", Code: -32600, Message: "invalid request"},
			want: "jsonrpc: thread/start: invalid request (code -32600)",
		},
		{
			name: "with detail",
			err:  protocol.JSONRPCCallError{Method: "prompt.submit", Code: 4001, Message: "invalid_params", Detail: "missing"},
			want: "jsonrpc: prompt.submit: invalid_params (code 4001): missing",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.err.Error())
		})
	}
}

func TestJSONRPCCallError_DetailIsTruncatedToTwoHundredRunes(t *testing.T) {
	conn := serveReply(t, map[string]any{
		"code": 1, "message": "bad",
		"data": map[string]any{"reason": strings.Repeat("é", 300)},
	})

	_, err := conn.Call(t.Context(), "m", nil)

	var callErr *protocol.JSONRPCCallError
	require.ErrorAs(t, err, &callErr)
	require.Equal(t, strings.Repeat("é", 200)+"…", callErr.Detail)
}

func TestJSONRPCCallError_UnreadableDataYieldsNoDetail(t *testing.T) {
	conn := serveReply(t, map[string]any{"code": 1, "message": "bad", "data": "plain string"})

	_, err := conn.Call(t.Context(), "m", nil)

	var callErr *protocol.JSONRPCCallError
	require.ErrorAs(t, err, &callErr)
	require.Empty(t, callErr.Detail)
}
