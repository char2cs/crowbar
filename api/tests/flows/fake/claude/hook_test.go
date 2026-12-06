package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type captureHandler struct {
	t      *testing.T
	status int
	reply  string
	body   string
	token  string
	kind   string
}

func (h *captureHandler) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	raw, err := io.ReadAll(r.Body)
	assert.NoError(h.t, err)
	h.body, h.token, h.kind = string(raw), r.Header.Get("X-Crowbar-Runner-Token"), r.Header.Get("Content-Type")
	w.WriteHeader(h.status)
	_, err = w.Write([]byte(h.reply))
	assert.NoError(h.t, err)
}

func TestHookRunHTTP(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		reply      string
		wantAnswer string
		wantErr    error
	}{
		{name: "answer", status: http.StatusOK, reply: " {\"decision\":\"block\"}\n", wantAnswer: "{\"decision\":\"block\"}"},
		{name: "empty", status: http.StatusOK},
		{name: "refused", status: http.StatusForbidden, reply: "no", wantErr: ErrHookRefused},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler := &captureHandler{t: t, status: tc.status, reply: tc.reply}
			server := httptest.NewServer(handler)
			defer server.Close()
			hook := Hook{Type: "http", URL: server.URL + "/tool_pre", Headers: map[string]string{"X-Crowbar-Runner-Token": "tok"}}
			answer, err := hook.Run(context.Background(), []byte(`{"a":1}`))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantAnswer, answer)
			require.Equal(t, `{"a":1}`, handler.body)
			require.Equal(t, "tok", handler.token)
			require.Equal(t, "application/json", handler.kind)
		})
	}
}

func TestHookRunCommand(t *testing.T) {
	tests := []struct {
		name       string
		command    string
		wantAnswer string
		wantErr    bool
	}{
		{name: "echoes stdin", command: "cat", wantAnswer: `{"a":1}`},
		{name: "fixed answer", command: "echo done", wantAnswer: "done"},
		{name: "failing command", command: "exit 3", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			answer, err := Hook{Type: "command", Command: tc.command}.Run(context.Background(), []byte(`{"a":1}`))
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantAnswer, answer)
		})
	}
}

func TestHookRunRejectsBadURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "unreachable", url: "http://127.0.0.1:1/x"},
		{name: "malformed", url: "::"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Hook{Type: "http", URL: tc.url}.Run(context.Background(), nil)
			require.Error(t, err)
		})
	}
}

func TestHookRoute(t *testing.T) {
	tests := []struct {
		name string
		hook Hook
		want string
	}{
		{name: "http", hook: Hook{Type: "http", URL: "http://127.0.0.1:1/v0/runners/x/hooks/claude/tool_pre"}, want: "tool_pre"},
		{name: "command", hook: Hook{Type: "command", Command: "curl -K /tmp/hook.curl http://h/hooks/session_start"}, want: "session_start"},
		{name: "empty command", hook: Hook{Type: "command"}, want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.hook.Route())
		})
	}
}
