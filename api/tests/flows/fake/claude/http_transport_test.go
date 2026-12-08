package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHTTPTransportRemembersTheSessionAndNotifiesWithoutAReply(t *testing.T) {
	for _, style := range []string{replyJSON, replyEvents} {
		t.Run(style, func(t *testing.T) {
			fake, server := newMCPFake(t, style)
			transport := &httpTransport{name: "crw", target: MCPServer{URL: server.URL}}
			id := 1
			reply, err := transport.exchange(context.Background(), id, rpcMessage{JSONRPC: jsonRPCVersion, ID: &id, Method: "initialize"})
			require.NoError(t, err)
			require.JSONEq(t, `{}`, string(reply.Result))
			require.NoError(t, transport.notify(context.Background(), rpcMessage{JSONRPC: jsonRPCVersion, Method: "notifications/initialized"}))
			require.NoError(t, transport.close())
			require.Equal(t, []string{"initialize", "notifications/initialized"}, fake.methods)
			require.Equal(t, []string{"", "sess-1"}, fake.sessions)
		})
	}
}

func TestHTTPTransportReportsAnUnreachableServer(t *testing.T) {
	transport := &httpTransport{name: "crw", target: MCPServer{URL: "http://127.0.0.1:1"}}
	require.Error(t, transport.notify(context.Background(), rpcMessage{JSONRPC: jsonRPCVersion, Method: "x"}))
}
