package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/rpc"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"

	"github.com/stretchr/testify/require"
)

type stdioPeer struct {
	toPeer   *io.PipeWriter
	fromPeer *io.PipeReader
	mutex    sync.Mutex
	methods  []string
	killed   int
}

func (p *stdioPeer) kill() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.killed++
	return p.toPeer.Close()
}

func (p *stdioPeer) reap() error {
	return nil
}

func (p *stdioPeer) seen() []string {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return append([]string(nil), p.methods...)
}

func (p *stdioPeer) serve(
	listing string,
	replyTo io.Writer,
	requests io.Reader,
) {
	scanner := bufio.NewScanner(requests)
	for scanner.Scan() {
		var message testkit.MCPMessage
		if json.Unmarshal(scanner.Bytes(), &message) != nil {
			continue
		}
		p.mutex.Lock()
		p.methods = append(p.methods, message.Method)
		p.mutex.Unlock()
		if message.ID == nil {
			continue
		}
		_, _ = fmt.Fprintln(replyTo, `{"jsonrpc":"2.0","method":"notifications/progress"}`)
		_, _ = fmt.Fprintf(replyTo, `{"jsonrpc":"2.0","id":%d,%s}`+"\n", *message.ID, stdioOutcome(message, listing))
	}
}

func stdioOutcome(
	message testkit.MCPMessage,
	listing string,
) string {
	switch {
	case message.Method == "tools/list":
		return `"result":{"tools":[` + listing + `]}`
	case message.Params["name"] == "explode":
		return `"error":{"code":-32000,"message":"boom"}`
	case message.Method == "tools/call":
		return `"result":{"content":[{"type":"text","text":"done"}]}`
	}
	return `"result":{}`
}

func newStdioPeer(
	t *testing.T,
	listing string,
) (
	peer *stdioPeer,
	transport *stdioTransport,
) {
	t.Helper()
	requests, toPeer := io.Pipe()
	fromPeer, replies := io.Pipe()
	peer = &stdioPeer{toPeer: toPeer, fromPeer: fromPeer}
	go func() {
		peer.serve(listing, replies, requests)
		_ = replies.Close()
	}()
	transport = newStdioTransport("crowbar", toPeer, fromPeer, peer.kill, peer.reap)
	t.Cleanup(func() { _ = transport.Close() })
	return peer, transport
}

func TestStdioTransportExchangesNewlineDelimitedMessages(t *testing.T) {
	peer, transport := newStdioPeer(t, `{"name":"set_chat_title"}`)
	client := &MCPClient{config: rpc.MCPConfig{"crowbar": {}}, transports: map[string]rpc.McpTransport{"crowbar": transport}, started: map[string]bool{}}
	result, err := client.Call(context.Background(), "crowbar", "set_chat_title", map[string]any{"title": "x"})
	require.NoError(t, err)
	require.JSONEq(t, `{"content":[{"type":"text","text":"done"}]}`, string(result))
	owner, err := client.Owner(context.Background(), "set_chat_title")
	require.NoError(t, err)
	require.Equal(t, "crowbar", owner)
	require.Equal(t, []string{"initialize", "notifications/initialized", "tools/call", "tools/list"}, peer.seen())
}

func TestStdioTransportReportsAnErrorReplyAndAMissingOne(t *testing.T) {
	_, transport := newStdioPeer(t, "")
	client := &MCPClient{config: rpc.MCPConfig{"crowbar": {}}, transports: map[string]rpc.McpTransport{"crowbar": transport}, started: map[string]bool{}}
	_, err := client.Call(context.Background(), "crowbar", "explode", nil)
	require.ErrorIs(t, err, rpc.ErrRemote)
	require.NoError(t, transport.Close())
	_, err = client.Call(context.Background(), "crowbar", "later", nil)
	require.Error(t, err)
}

func TestStdioTransportEndsWhenThePeerCloses(t *testing.T) {
	input, output := io.Pipe()
	transport := newStdioTransport("crowbar", output, input, func() error { return nil }, func() error { return nil })
	require.NoError(t, input.Close())
	_, err := transport.Exchange(context.Background(), 1, rpc.Message{JSONRPC: rpc.JsonRPCVersion, Method: "x"})
	require.Error(t, err)
}

func TestStdioTransportKillsThePeerWhenTheCallIsCancelled(t *testing.T) {
	peer, transport := newStdioPeer(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := transport.Exchange(ctx, 99, rpc.Message{JSONRPC: rpc.JsonRPCVersion, Method: "silent"})
	require.Error(t, err)
	peer.mutex.Lock()
	defer peer.mutex.Unlock()
	require.Positive(t, peer.killed)
}

func TestStartStdioRunsTheConfiguredCommand(t *testing.T) {
	script := `while IFS= read -r line; do id=${line#*\"id\":}; id=${id%%,*}; case $line in *'"id"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{}}\n' "$id";; esac; done`
	transport, err := startStdio(context.Background(), "crowbar", rpc.MCPServer{Command: "sh", Args: []string{"-c", script}})
	require.NoError(t, err)
	reply, err := transport.Exchange(context.Background(), 7, rpc.Message{JSONRPC: rpc.JsonRPCVersion, ID: new(7), Method: "ping"})
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(reply.Result))
	require.NoError(t, transport.Close())
}

func TestStartStdioReportsAMissingCommand(t *testing.T) {
	transport, err := startStdio(context.Background(), "crowbar", rpc.MCPServer{Command: "/nonexistent/crowbar-binary"})
	require.NoError(t, err)
	_, err = transport.Exchange(context.Background(), 1, rpc.Message{JSONRPC: rpc.JsonRPCVersion, ID: new(1), Method: "ping"})
	require.Error(t, err)
	require.NoError(t, transport.Close())
}
