package mcp

import (
	"context"
	"testing"

	mcpkit "github.com/char2cs/crowbar/api/tests/flows/fake/mcp/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp/rpc"

	"github.com/stretchr/testify/require"
)

func TestHTTPTransportRemembersTheSessionAndNotifiesWithoutAReply(t *testing.T) {
	for _, style := range []string{mcpkit.ReplyJSON, mcpkit.ReplyEvents} {
		t.Run(style, func(t *testing.T) {
			fake, server := mcpkit.NewMCPFake(t, style)
			transport := &httpTransport{name: "crw", target: rpc.MCPServer{URL: server.URL}}
			id := 1
			reply, err := transport.Exchange(context.Background(), id, rpc.Message{JSONRPC: rpc.JsonRPCVersion, ID: &id, Method: "initialize"})
			require.NoError(t, err)
			require.JSONEq(t, `{}`, string(reply.Result))
			require.NoError(t, transport.Notify(context.Background(), rpc.Message{JSONRPC: rpc.JsonRPCVersion, Method: "notifications/initialized"}))
			require.NoError(t, transport.Close())
			require.Equal(t, []string{"initialize", "notifications/initialized"}, fake.Methods)
			require.Equal(t, []string{"", "sess-1"}, fake.Sessions)
		})
	}
}

func TestHTTPTransportReportsAnUnreachableServer(t *testing.T) {
	transport := &httpTransport{name: "crw", target: rpc.MCPServer{URL: "http://127.0.0.1:1"}}
	require.Error(t, transport.Notify(context.Background(), rpc.Message{JSONRPC: rpc.JsonRPCVersion, Method: "x"}))
}
