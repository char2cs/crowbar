package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/rpc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	ReplyJSON   = "json"
	replyEvents = "events"
)

type mcpMessage struct {
	ID     *int           `json:"id"`
	Method string         `json:"method"`
	Params map[string]any `json:"params"`
}

type mcpFake struct {
	t        *testing.T
	mutex    sync.Mutex
	methods  []string
	sessions []string
	tokens   []string
	Args     []map[string]any
	tools    []string
	style    string
}

func (f *mcpFake) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	var message mcpMessage
	assert.NoError(f.t, json.NewDecoder(r.Body).Decode(&message))
	f.note(r, message)
	if message.ID == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	w.Header().Set("Mcp-Session-Id", "sess-1")
	body := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,%s}`, *message.ID, f.outcome(message))
	if f.style == replyEvents {
		w.Header().Set("Content-Type", "text/event-stream")
		body = "event: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\"}\n\ndata: " + body + "\n\n"
	}
	_, err := fmt.Fprint(w, body)
	assert.NoError(f.t, err)
}

func (f *mcpFake) note(
	r *http.Request,
	message mcpMessage,
) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.methods = append(f.methods, message.Method)
	f.sessions = append(f.sessions, r.Header.Get("Mcp-Session-Id"))
	f.tokens = append(f.tokens, r.Header.Get("Authorization"))
	if arguments, ok := message.Params["arguments"].(map[string]any); ok {
		f.Args = append(f.Args, arguments)
	}
}

func (f *mcpFake) outcome(
	message mcpMessage,
) string {
	switch {
	case message.Method == "tools/list":
		return `"result":{"tools":[` + f.listing() + `]}`
	case message.Params["name"] == "explode":
		return `"error":{"code":-32000,"message":"boom"}`
	case message.Method == "tools/call":
		return `"result":{"content":[{"type":"text","text":"done"}]}`
	}
	return `"result":{}`
}

func (f *mcpFake) listing() string {
	names := make([]string, 0, len(f.tools))
	for _, name := range f.tools {
		names = append(names, fmt.Sprintf(`{"name":%q}`, name))
	}
	return strings.Join(names, ",")
}

func NewMCPFake(
	t *testing.T,
	style string,
	tools ...string,
) (
	fake *mcpFake,
	server *httptest.Server,
) {
	t.Helper()
	fake = &mcpFake{t: t, tools: tools, style: style}
	server = httptest.NewServer(fake)
	t.Cleanup(server.Close)
	return fake, server
}

func TestMCPClientCall(t *testing.T) {
	tests := []struct {
		name  string
		style string
	}{
		{name: "json reply", style: ReplyJSON},
		{name: "event stream reply", style: replyEvents},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake, server := NewMCPFake(t, tc.style, "branch_out")
			client := NewMCPClient(rpc.MCPConfig{"crw_git": {URL: server.URL, Headers: map[string]string{"Authorization": "Bearer tok"}}})
			result, err := client.Call(context.Background(), "crw_git", "branch_out", map[string]any{"base": "main"})
			require.NoError(t, err)
			require.JSONEq(t, `{"content":[{"type":"text","text":"done"}]}`, string(result))
			require.Equal(t, []string{"initialize", "notifications/initialized", "tools/call"}, fake.methods)
			require.Equal(t, []string{"", "sess-1", "sess-1"}, fake.sessions)
			require.Equal(t, []string{"Bearer tok", "Bearer tok", "Bearer tok"}, fake.tokens)
			require.Equal(t, []map[string]any{{"base": "main"}}, fake.Args)
		})
	}
}

func TestMCPClientReportsAnErrorReply(t *testing.T) {
	_, server := NewMCPFake(t, ReplyJSON, "branch_out")
	_, err := NewMCPClient(rpc.MCPConfig{"crw_git": {URL: server.URL}}).Call(context.Background(), "crw_git", "explode", nil)
	require.ErrorIs(t, err, rpc.ErrRemote)
}

func TestMCPClientCallInitialisesOnce(t *testing.T) {
	fake, server := NewMCPFake(t, ReplyJSON)
	client := NewMCPClient(rpc.MCPConfig{"crw": {URL: server.URL}})
	_, first := client.Call(context.Background(), "crw", "x", nil)
	_, second := client.Call(context.Background(), "crw", "x", nil)
	require.NoError(t, first)
	require.NoError(t, second)
	require.Equal(t, []string{"initialize", "notifications/initialized", "tools/call", "tools/call"}, fake.methods)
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
	require.ErrorIs(t, err, hook.ErrHookRefused)
}

func TestMCPClientOwner(t *testing.T) {
	_, core := NewMCPFake(t, ReplyJSON, "get_chat_log")
	_, git := NewMCPFake(t, replyEvents, "branch_out", "get_review_scope")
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
