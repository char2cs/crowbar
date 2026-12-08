//go:build testhooks

package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnnounceReady(
	t *testing.T,
) {
	t.Setenv("CROWBAR_HOME", t.TempDir())
	socket := filepath.Join(t.TempDir(), "e.sock")
	tests := []struct {
		name    string
		address string
		want    string
	}{
		{name: "unix socket is announced behind the fault proxy", address: "unix://" + socket, want: "crowbar: ready address=unix://" + socket + ".hooks\n"},
		{name: "tcp is announced as is", address: "tcp://127.0.0.1:3737", want: "crowbar: ready address=tcp://127.0.0.1:3737\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, announceReady(&out, tt.address))
			assert.Equal(t, tt.want, out.String())
		})
	}
}

func chatUpstream(
	w http.ResponseWriter,
	r *http.Request,
) {
	switch r.URL.Path {
	case "/v0/projects/p/repos/r/chats/live":
		_, _ = w.Write([]byte(`{"id":"live","liveRunnerId":"seg-1"}`))
	case "/v0/projects/p/repos/r/chats/gone":
		http.NotFound(w, r)
	case "/v0/projects/p/repos/r/chats/garbled":
		_, _ = w.Write([]byte(`nope`))
	default:
		w.WriteHeader(http.StatusTeapot)
	}
}

func TestReadsSegid(
	t *testing.T,
) {
	upstream := http.HandlerFunc(chatUpstream)
	tests := []struct {
		name   string
		method string
		target string
		status int
		body   string
	}{
		{name: "live chat", method: http.MethodGet, target: "/testhooks/segid?chat=/v0/projects/p/repos/r/chats/live", status: http.StatusOK, body: `{"segid":"seg-1"}`},
		{name: "unknown chat", method: http.MethodGet, target: "/testhooks/segid?chat=/v0/projects/p/repos/r/chats/gone", status: http.StatusBadGateway, body: "Bad Gateway"},
		{name: "unreadable chat", method: http.MethodGet, target: "/testhooks/segid?chat=/v0/projects/p/repos/r/chats/garbled", status: http.StatusBadGateway, body: "Bad Gateway"},
		{name: "not a chat path", method: http.MethodGet, target: "/testhooks/segid?chat=/v0/projects", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "outside the api", method: http.MethodGet, target: "/testhooks/segid?chat=/other/chats/x", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "needs get", method: http.MethodPost, target: "/testhooks/segid?chat=/v0/projects/p/repos/r/chats/live", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "other routes pass through", method: http.MethodGet, target: "/v0/projects", status: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			readsSegid(upstream).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.target, nil))
			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.body, strings.TrimSpace(rec.Body.String()))
		})
	}
}

func TestAnnounceReady_UnbindableSocket(
	t *testing.T,
) {
	t.Setenv("CROWBAR_HOME", t.TempDir())
	var out bytes.Buffer
	require.Error(t, announceReady(&out, "unix://"+filepath.Join(t.TempDir(), "absent", "e.sock")))
	assert.Empty(t, out.String())
}
