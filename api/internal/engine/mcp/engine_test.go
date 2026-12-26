package mcp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func TestServe_ServerNameIsPerCall(t *testing.T) {
	for _, name := range []string{"crw", "crw_git"} {
		out, _ := mcp.New("1").Serve(context.Background(), mcp.Request{
			Server: name,
			Body:   []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`),
		}, &fakeTools{})
		require.Contains(t, string(out), `"name":"`+name+`"`)
		require.NotContains(t, string(out), "instructions")
	}
}

func TestEngine_Serve_AdvertisesItsIdentity(t *testing.T) {
	out, send := serve(t, &fakeTools{}, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	require.True(t, send)
	require.JSONEq(t, `{"jsonrpc":"2.0","id":1,"result":{
		"protocolVersion":"2025-11-25",
		"capabilities":{"tools":{"listChanged":true}},
		"serverInfo":{"name":"crw_git","version":"test"},
		"instructions":"Reads reviews."}}`, out)
}
