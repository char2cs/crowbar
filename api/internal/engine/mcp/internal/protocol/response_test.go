package protocol_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/protocol"
)

func TestNewError_ShapesJSONRPCError(t *testing.T) {
	resp := protocol.NewError(json.RawMessage(`3`), protocol.CodeMethodNotFound, "no such method")
	b, err := json.Marshal(resp)
	require.NoError(t, err)
	require.JSONEq(t,
		`{"jsonrpc":"2.0","id":3,"error":{"code":-32601,"message":"no such method"}}`,
		string(b))
}

func TestNewResult_OmitsErrorField(t *testing.T) {
	resp, err := protocol.NewResult(json.RawMessage(`1`), map[string]string{"ok": "yes"})
	require.NoError(t, err)
	b, err := json.Marshal(resp)
	require.NoError(t, err)
	require.JSONEq(t, `{"jsonrpc":"2.0","id":1,"result":{"ok":"yes"}}`, string(b))
}

func TestNewResult_FailsOnAnUnencodableResult(t *testing.T) {
	_, err := protocol.NewResult(json.RawMessage(`1`), make(chan int))
	require.Error(t, err)
}

func TestEncode_EncodesTheResponse(t *testing.T) {
	out := protocol.Encode(protocol.NewError(json.RawMessage(`2`), protocol.CodeParseError, "bad"))
	require.JSONEq(t, `{"jsonrpc":"2.0","id":2,"error":{"code":-32700,"message":"bad"}}`, string(out))
}

func TestFail_EncodesAnErrorResponse(t *testing.T) {
	out := protocol.Fail(json.RawMessage(`4`), protocol.CodeInvalidParams, "bad")
	require.JSONEq(t, `{"jsonrpc":"2.0","id":4,"error":{"code":-32602,"message":"bad"}}`, string(out))
}

func TestReply_EncodesAResultOrAnInternalError(t *testing.T) {
	cases := []struct {
		name   string
		result any
		want   string
	}{
		{name: "result", result: map[string]int{"n": 1}, want: `{"jsonrpc":"2.0","id":9,"result":{"n":1}}`},
		{name: "unencodable", result: make(chan int), want: `{"jsonrpc":"2.0","id":9,"error":{"code":-32603,"message":"encode result: mcp: marshal result: json: unsupported type: chan int"}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.JSONEq(t, tc.want, string(protocol.Reply(json.RawMessage(`9`), tc.result)))
		})
	}
}
