package mcp_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type fakeTools struct {
	called     string
	calledArgs string
	err        error
	count      int
}

func (f *fakeTools) Tools() (tools []mcp.Tool) {
	for i := range f.count {
		tools = append(tools, mcp.Tool{
			Name:        fmt.Sprintf("tool_%d", i),
			Description: "Set this chat's title.",
			InputSchema: json.RawMessage(`{"type":"object"}`),
		})
	}
	return tools
}

func (f *fakeTools) Call(
	_ context.Context,
	name string,
	args json.RawMessage,
) (
	string,
	error,
) {
	f.called, f.calledArgs = name, string(args)
	if f.err != nil {
		return "", f.err
	}
	return "titled", nil
}

type imageTools struct{ fakeTools }

func (imageTools) CallWithImages(
	context.Context,
	string,
	json.RawMessage,
) (
	string,
	[]mcp.Image,
	error,
) {
	return "shot", []mcp.Image{{MIMEType: "image/png", Data: "iVBOR"}}, nil
}

func serve(
	t *testing.T,
	tools mcp.ToolSet,
	body string,
) (
	out string,
	send bool,
) {
	t.Helper()
	request := mcp.Request{Server: "crw_git", Instructions: "Reads reviews.", Body: []byte(body)}
	raw, send := mcp.New("test").Serve(context.Background(), request, tools)
	return string(raw), send
}

func TestNew_ReturnsAnEngineThatForwardsToolCalls(t *testing.T) {
	f := &fakeTools{}
	out, _ := serve(t, f, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"set_chat_title","arguments":{"title":"Hi"}}}`)
	require.Equal(t, "set_chat_title", f.called)
	require.JSONEq(t, `{"title":"Hi"}`, f.calledArgs)
	require.JSONEq(t, `{"jsonrpc":"2.0","id":3,"result":{"isError":false,"content":[{"type":"text","text":"titled"}]}}`, out)
}
