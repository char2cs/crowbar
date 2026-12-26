package mcp

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/rpc"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"

	"github.com/stretchr/testify/require"
)

func TestMCPClientCall(t *testing.T) {
	tests := []struct {
		name  string
		style string
	}{
		{name: "json reply", style: testkit.ReplyJSON},
		{name: "event stream reply", style: testkit.ReplyEvents},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake, server := testkit.NewMCPFake(t, tc.style, "branch_out")
			client := NewMCPClient(rpc.MCPConfig{"crw_git": {URL: server.URL, Headers: map[string]string{"Authorization": "Bearer tok"}}})
			result, err := client.Call(context.Background(), "crw_git", "branch_out", map[string]any{"base": "main"})
			require.NoError(t, err)
			require.JSONEq(t, `{"content":[{"type":"text","text":"done"}]}`, string(result))
			require.Equal(t, []string{"initialize", "notifications/initialized", "tools/call"}, fake.Methods)
			require.Equal(t, []string{"", "sess-1", "sess-1"}, fake.Sessions)
			require.Equal(t, []string{"Bearer tok", "Bearer tok", "Bearer tok"}, fake.Tokens)
			require.Equal(t, []map[string]any{{"base": "main"}}, fake.Args)
		})
	}
}

func TestMCPClientReportsAnErrorReply(t *testing.T) {
	_, server := testkit.NewMCPFake(t, testkit.ReplyJSON, "branch_out")
	_, err := NewMCPClient(rpc.MCPConfig{"crw_git": {URL: server.URL}}).Call(context.Background(), "crw_git", "explode", nil)
	require.ErrorIs(t, err, rpc.ErrRemote)
}

func TestMCPClientCallInitialisesOnce(t *testing.T) {
	fake, server := testkit.NewMCPFake(t, testkit.ReplyJSON)
	client := NewMCPClient(rpc.MCPConfig{"crw": {URL: server.URL}})
	_, first := client.Call(context.Background(), "crw", "x", nil)
	_, second := client.Call(context.Background(), "crw", "x", nil)
	require.NoError(t, first)
	require.NoError(t, second)
	require.Equal(t, []string{"initialize", "notifications/initialized", "tools/call", "tools/call"}, fake.Methods)
}

func TestMCPClientRejectsUnknownServer(t *testing.T) {
	_, err := NewMCPClient(rpc.MCPConfig{}).Call(context.Background(), "nope", "x", nil)
	require.ErrorIs(t, err, ErrUnknownServer)
}

type statusHandler struct {
	status int
}

func (h statusHandler) ServeHTTP(
	w http.ResponseWriter,
	_ *http.Request,
) {
	w.WriteHeader(h.status)
}

func TestMCPClientReportsRefusal(t *testing.T) {
	server := httptest.NewServer(statusHandler{status: http.StatusNotFound})
	defer server.Close()
	_, err := NewMCPClient(rpc.MCPConfig{"crw": {URL: server.URL}}).Call(context.Background(), "crw", "x", nil)
	require.ErrorIs(t, err, hook.ErrRefused)
}

func TestMCPClientOwner(t *testing.T) {
	_, core := testkit.NewMCPFake(t, testkit.ReplyJSON, "get_chat_log")
	_, git := testkit.NewMCPFake(t, testkit.ReplyEvents, "branch_out", "get_review_scope")
	client := NewMCPClient(rpc.MCPConfig{"crw": {URL: core.URL}, "crw_git": {URL: git.URL}})
	tests := []struct {
		name    string
		tool    string
		want    string
		wantErr error
	}{
		{name: "core tool", tool: "get_chat_log", want: "crw"},
		{name: "extension tool", tool: "get_review_scope", want: "crw_git"},
		{name: "nobody", tool: "missing", wantErr: ErrUnknownTool},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			owner, err := client.Owner(context.Background(), tc.tool)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, owner)
		})
	}
}

type orphanHandler struct{}

func (orphanHandler) ServeHTTP(
	w http.ResponseWriter,
	_ *http.Request,
) {
	w.Header().Set("Content-Type", "text/event-stream")
	_, _ = fmt.Fprint(w, "data: {\"jsonrpc\":\"2.0\",\"id\":99,\"result\":{}}\n\n")
}

func TestMCPClientReportsMissingReply(t *testing.T) {
	server := httptest.NewServer(orphanHandler{})
	defer server.Close()
	_, err := NewMCPClient(rpc.MCPConfig{"crw": {URL: server.URL}}).Call(context.Background(), "crw", "x", nil)
	require.ErrorIs(t, err, ErrNoReply)
}
