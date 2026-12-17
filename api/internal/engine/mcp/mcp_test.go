package mcp_test

import (
	"context"
	"encoding/json"
	"errors"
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
	request := mcp.Request{Server: "crw_git", Version: "test", Instructions: "Reads reviews.", Body: []byte(body)}
	raw, send := mcp.New("test").Serve(context.Background(), request, tools)
	return string(raw), send
}

func TestServe_ReplyShapes(t *testing.T) {
	cases := []struct {
		name  string
		tools mcp.ToolSet
		body  string
		send  bool
		want  string
	}{
		{
			name:  "notification gets no reply",
			tools: &fakeTools{},
			body:  `{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		},
		{
			name:  "ping returns an empty result",
			tools: &fakeTools{},
			body:  `{"jsonrpc":"2.0","id":6,"method":"ping"}`,
			send:  true,
			want:  `{"jsonrpc":"2.0","id":6,"result":{}}`,
		},
		{
			name:  "unknown method is an rpc error",
			tools: &fakeTools{},
			body:  `{"jsonrpc":"2.0","id":5,"method":"resources/list"}`,
			send:  true,
			want:  `{"jsonrpc":"2.0","id":5,"error":{"code":-32601,"message":"unsupported method resources/list"}}`,
		},
		{
			name:  "malformed json is a parse error",
			tools: &fakeTools{},
			body:  `{not json`,
			send:  true,
			want:  `{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"invalid JSON"}}`,
		},
		{
			name:  "tools/call without a name is invalid params",
			tools: &fakeTools{},
			body:  `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{}}`,
			send:  true,
			want:  `{"jsonrpc":"2.0","id":8,"error":{"code":-32602,"message":"params must carry a tool name"}}`,
		},
		{
			name:  "tool failure is a tool error not an rpc error",
			tools: &fakeTools{err: errors.New("thread not visible")},
			body:  `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"x","arguments":{}}}`,
			send:  true,
			want:  `{"jsonrpc":"2.0","id":4,"result":{"isError":true,"content":[{"type":"text","text":"thread not visible"}]}}`,
		},
		{
			name:  "image tool set answers with image content",
			tools: &imageTools{},
			body:  `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"x","arguments":{}}}`,
			send:  true,
			want: `{"jsonrpc":"2.0","id":7,"result":{"isError":false,"content":[
				{"type":"text","text":"shot"},
				{"type":"image","data":"iVBOR","mimeType":"image/png"}]}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, send := serve(t, tc.tools, tc.body)
			require.Equal(t, tc.send, send)
			requireReply(t, tc.want, out)
		})
	}
}

func requireReply(
	t *testing.T,
	want string,
	got string,
) {
	t.Helper()
	if want == "" {
		require.Empty(t, got)
		return
	}
	require.JSONEq(t, want, got)
}

func TestServe_ToolsCallPassesNameAndArguments(t *testing.T) {
	f := &fakeTools{}
	out, _ := serve(t, f, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"set_chat_title","arguments":{"title":"Hi"}}}`)
	require.Equal(t, "set_chat_title", f.called)
	require.JSONEq(t, `{"title":"Hi"}`, f.calledArgs)
	require.JSONEq(t, `{"jsonrpc":"2.0","id":3,"result":{"isError":false,"content":[{"type":"text","text":"titled"}]}}`, out)
}

type listReply struct {
	Result struct {
		Tools      []map[string]any `json:"tools"`
		NextCursor string           `json:"nextCursor"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func listTools(
	t *testing.T,
	count int,
	params string,
) (
	reply listReply,
	out string,
) {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":2,"method":"tools/list"`
	if params != "" {
		body += `,"params":` + params
	}
	out, send := serve(t, &fakeTools{count: count}, body+`}`)
	require.True(t, send)
	require.NoError(t, json.Unmarshal([]byte(out), &reply))
	return reply, out
}

func TestServe_ToolsList(t *testing.T) {
	cases := []struct {
		name      string
		count     int
		params    string
		wantTools int
		wantNext  string
	}{
		{name: "no tools emits an array", count: 0, wantTools: 0},
		{name: "one page", count: 3, wantTools: 3},
		{name: "first page carries nextCursor", count: 60, wantTools: 50, wantNext: "50"},
		{name: "second page follows the cursor", count: 60, params: `{"cursor":"50"}`, wantTools: 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reply, out := listTools(t, tc.count, tc.params)
			require.Nil(t, reply.Error)
			require.NotNil(t, reply.Result.Tools)
			require.Len(t, reply.Result.Tools, tc.wantTools)
			require.Equal(t, tc.wantNext, reply.Result.NextCursor)
			require.NotContains(t, out, "outputSchema")
		})
	}
}

func TestServe_ToolsListRejectsBadParams(t *testing.T) {
	cases := []struct {
		name   string
		params string
		want   string
	}{
		{name: "bad cursor", params: `{"cursor":"zz"}`, want: `mcp: invalid cursor "zz"`},
		{name: "unparseable params", params: `[1]`, want: "invalid params"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reply, _ := listTools(t, 3, tc.params)
			require.NotNil(t, reply.Error)
			require.Equal(t, -32602, reply.Error.Code)
			require.Equal(t, tc.want, reply.Error.Message)
		})
	}
}

func TestServe_ServerNameIsPerCall(t *testing.T) {
	for _, name := range []string{"crw", "crw_git"} {
		out, _ := mcp.Serve(context.Background(), mcp.Request{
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
