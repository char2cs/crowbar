package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEngine_Serve_AdvertisesItsIdentity(t *testing.T) {
	out, send := serve(t, &fakeTools{}, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	require.True(t, send)
	require.JSONEq(t, `{"jsonrpc":"2.0","id":1,"result":{
		"protocolVersion":"2025-11-25",
		"capabilities":{"tools":{"listChanged":true}},
		"serverInfo":{"name":"crw_git","version":"test"},
		"instructions":"Reads reviews."}}`, out)
}
