//go:build testhooks

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadsToken(
	t *testing.T,
) {
	home := t.TempDir()
	runner := filepath.Join(home, "projects", "p", "slug", "default", "chats", "runners", "seg-1-claude")
	other := filepath.Join(home, "projects", "p", "slug", "default", "chats", "runners", "seg-10-claude")
	for dir, token := range map[string]string{runner: "tok-1", other: "tok-10"} {
		require.NoError(t, os.MkdirAll(dir, 0o700))
		curl := "header = \"X-Crowbar-Runner-Token: " + token + "\"\nheader = \"Content-Type: application/json\"\ndata-binary = \"@-\"\n"
		require.NoError(t, os.WriteFile(filepath.Join(dir, "hook.curl"), []byte(curl), 0o600))
	}
	upstream := http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		switch r.URL.Path {
		case "/v1/spaces/p/threads/live":
			_, _ = w.Write([]byte(`{"success":true,"data":{"id":"live","liveRunnerId":"seg-1"}}`))
		case "/v1/spaces/p/threads/idle":
			_, _ = w.Write([]byte(`{"success":true,"data":{"id":"idle","liveRunnerId":""}}`))
		case "/v1/spaces/p/threads/orphan":
			_, _ = w.Write([]byte(`{"success":true,"data":{"id":"orphan","liveRunnerId":"seg-2"}}`))
		default:
			w.WriteHeader(http.StatusTeapot)
		}
	})
	tests := []struct {
		name   string
		method string
		target string
		status int
		body   string
	}{
		{name: "live runner", method: http.MethodGet, target: "/testhooks/token?chat=/v1/spaces/p/threads/live", status: http.StatusOK, body: `{"token":"tok-1"}`},
		{name: "idle chat", method: http.MethodGet, target: "/testhooks/token?chat=/v1/spaces/p/threads/idle", status: http.StatusNotFound, body: "Not Found"},
		{name: "runner without a token file", method: http.MethodGet, target: "/testhooks/token?chat=/v1/spaces/p/threads/orphan", status: http.StatusNotFound, body: "Not Found"},
		{name: "not a chat path", method: http.MethodGet, target: "/testhooks/token?chat=/v1/spaces", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "needs get", method: http.MethodPost, target: "/testhooks/token?chat=/v1/spaces/p/threads/live", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "other routes pass through", method: http.MethodGet, target: "/v1/spaces", status: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			readsToken(upstream, home).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.target, nil))
			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.body, strings.TrimSpace(rec.Body.String()))
		})
	}
}
