package jsonrpcwire_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func serveReply(
	t *testing.T,
	errorBody map[string]any,
) *jsonrpcconn.JSONRPCConn {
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
		err  jsonrpcwire.JSONRPCCallError
		want string
	}{
		{
			name: "without detail",
			err:  jsonrpcwire.JSONRPCCallError{Method: "thread/start", Code: -32600, Message: "invalid request"},
			want: "jsonrpc: thread/start: invalid request (code -32600)",
		},
		{
			name: "with detail",
			err:  jsonrpcwire.JSONRPCCallError{Method: "prompt.submit", Code: 4001, Message: "invalid_params", Detail: "missing"},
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

	var callErr *jsonrpcwire.JSONRPCCallError
	require.ErrorAs(t, err, &callErr)
	require.Equal(t, strings.Repeat("é", 200)+"…", callErr.Detail)
}

func TestJSONRPCCallError_UnreadableDataYieldsNoDetail(t *testing.T) {
	conn := serveReply(t, map[string]any{"code": 1, "message": "bad", "data": "plain string"})

	_, err := conn.Call(t.Context(), "m", nil)

	var callErr *jsonrpcwire.JSONRPCCallError
	require.ErrorAs(t, err, &callErr)
	require.Empty(t, callErr.Detail)
}

func serveStdio(
	t *testing.T,
	script func(*testutil.LinePeer),
) *jsonrpcconn.JSONRPCConn {
	t.Helper()
	conn, peer := openStdioConn(t)
	go script(peer)
	return conn
}

func readJSONRPCRequest(peer *testutil.LinePeer) (
	req jsonrpcRequest,
	err error,
) {
	msg, err := peer.Read()
	if err != nil {
		return jsonrpcRequest{}, err
	}
	return req, json.Unmarshal(msg, &req)
}

func openStdioConn(t *testing.T) (
	conn *jsonrpcconn.JSONRPCConn,
	peer *testutil.LinePeer,
) {
	t.Helper()
	in, out, peer := testutil.StdioPipe(t)
	conn = jsonrpcconn.NewJSONRPC(jsonrpcconn.JSONRPCStdio{In: in, Out: out})
	t.Cleanup(func() { _ = conn.Close() })
	return conn, peer
}

type jsonrpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
}
