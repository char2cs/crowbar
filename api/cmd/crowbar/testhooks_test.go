//go:build testhooks

package main

import (
	"bytes"
	"net"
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
			require.NoError(t, announceReady(t.Context(), &out, tt.address, newHookClock(), newHookExit(), newHookCrash(), newHookLeases()))
			assert.Equal(t, tt.want, out.String())
		})
	}
}

func chatUpstream(
	w http.ResponseWriter,
	r *http.Request,
) {
	switch r.URL.Path {
	case "/v1/spaces/p/threads/live":
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":"live","liveRunnerId":"seg-1"}}`))
	case "/v1/spaces/p/threads/gone":
		http.NotFound(w, r)
	case "/v1/spaces/p/threads/garbled":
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
		{name: "live chat", method: http.MethodGet, target: "/testhooks/segid?chat=/v1/spaces/p/threads/live", status: http.StatusOK, body: `{"segid":"seg-1"}`},
		{name: "unknown chat", method: http.MethodGet, target: "/testhooks/segid?chat=/v1/spaces/p/threads/gone", status: http.StatusBadGateway, body: "Bad Gateway"},
		{name: "unreadable chat", method: http.MethodGet, target: "/testhooks/segid?chat=/v1/spaces/p/threads/garbled", status: http.StatusBadGateway, body: "Bad Gateway"},
		{name: "not a chat path", method: http.MethodGet, target: "/testhooks/segid?chat=/v1/spaces", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "outside the api", method: http.MethodGet, target: "/testhooks/segid?chat=/other/chats/x", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "needs get", method: http.MethodPost, target: "/testhooks/segid?chat=/v1/spaces/p/threads/live", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "other routes pass through", method: http.MethodGet, target: "/v1/spaces", status: http.StatusTeapot},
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
	require.Error(t, announceReady(t.Context(), &out, "unix://"+filepath.Join(t.TempDir(), "absent", "e.sock"), newHookClock(), newHookExit(), newHookCrash(), newHookLeases()))
	assert.Empty(t, out.String())
}

func TestAnnounceReady_AfterKilledEngine(
	t *testing.T,
) {
	t.Setenv("CROWBAR_HOME", t.TempDir())
	socket := filepath.Join(t.TempDir(), "e.sock")
	leftover, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket+".hooks")
	require.NoError(t, err)
	leftover.(*net.UnixListener).SetUnlinkOnClose(false)
	require.NoError(t, leftover.Close())
	var out bytes.Buffer
	require.NoError(t, announceReady(t.Context(), &out, "unix://"+socket, newHookClock(), newHookExit(), newHookCrash(), newHookLeases()))
	assert.Equal(t, "crowbar: ready address=unix://"+socket+".hooks\n", out.String())
}
