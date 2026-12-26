package protocol_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/protocol"
)

func TestRequest_DecodesIDAndParams(t *testing.T) {
	var req protocol.Request
	require.NoError(t, json.Unmarshal([]byte(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"x"}}`), &req))
	require.Equal(t, "2.0", req.JSONRPC)
	require.Equal(t, "tools/call", req.Method)
	require.JSONEq(t, `{"name":"x"}`, string(req.Params))
	require.False(t, req.IsNotification())
}

func TestRequest_IsNotification(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{name: "no id", body: `{"jsonrpc":"2.0","method":"notifications/initialized"}`, want: true},
		{name: "explicit null id", body: `{"jsonrpc":"2.0","id":null,"method":"notifications/initialized"}`, want: true},
		{name: "numeric id", body: `{"jsonrpc":"2.0","id":1,"method":"ping"}`, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var req protocol.Request
			require.NoError(t, json.Unmarshal([]byte(tc.body), &req))
			require.Equal(t, tc.want, req.IsNotification())
		})
	}
}
