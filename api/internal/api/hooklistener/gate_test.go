package hooklistener_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
)

const (
	hookPath = "/v1/spaces/s1/runners/seg-1/hooks/claude/tool_pre"
	mcpPath  = "/v1/runners/seg-1/mcp/crw"
)

func gateStatus(
	t *testing.T,
	method string,
	path string,
) (
	status int,
	reached bool,
) {
	t.Helper()
	next := http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		reached = true
		w.WriteHeader(http.StatusOK)
	})
	rec := httptest.NewRecorder()
	hooklistener.Gate(next).ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), method, path, nil))
	return rec.Code, reached
}

func TestGate(t *testing.T) {
	cases := []struct {
		name    string
		method  string
		path    string
		allowed bool
		status  int
	}{
		{"hook post", http.MethodPost, hookPath, true, http.StatusOK},
		{"hook post other provider", http.MethodPost, "/v1/spaces/s1/runners/seg-1/hooks/codex/session_start", true, http.StatusOK},
		{"mcp post", http.MethodPost, mcpPath, true, http.StatusOK},
		{"mcp get", http.MethodGet, mcpPath, true, http.StatusOK},
		{"mcp extension server", http.MethodPost, "/v1/runners/seg-1/mcp/crw_ext", true, http.StatusOK},
		{"hook get", http.MethodGet, hookPath, false, http.StatusNotFound},
		{"hook delete", http.MethodDelete, hookPath, false, http.StatusNotFound},
		{"mcp delete", http.MethodDelete, mcpPath, false, http.StatusNotFound},
		{"mcp put", http.MethodPut, mcpPath, false, http.StatusNotFound},
		{"v0 hook route", http.MethodPost, "/v0/projects/p1/repos/r1/chats/runners/seg-1/hooks/claude/tool_pre", false, http.StatusNotFound},
		{"stream", http.MethodGet, "/v1/stream", false, http.StatusNotFound},
		{"hook extra segment", http.MethodPost, hookPath + "/extra", false, http.StatusNotFound},
		{"hook empty runner", http.MethodPost, "/v1/spaces/s1/runners//hooks/claude/tool_pre", false, http.StatusNotFound},
		{"hook missing event", http.MethodPost, "/v1/spaces/s1/runners/seg-1/hooks/claude", false, http.StatusNotFound},
		{"mcp missing server", http.MethodPost, "/v1/runners/seg-1/mcp", false, http.StatusNotFound},
		{"mcp extra segment", http.MethodPost, mcpPath + "/extra", false, http.StatusNotFound},
		{"unrelated v1", http.MethodPost, "/v1/spaces/s1/threads", false, http.StatusNotFound},
		{"root", http.MethodPost, "/anything", false, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, reached := gateStatus(t, tc.method, tc.path)

			assert.Equal(t, tc.allowed, reached)
			assert.Equal(t, tc.status, status)
		})
	}
}
