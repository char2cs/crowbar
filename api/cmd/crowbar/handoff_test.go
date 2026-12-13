package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHandoffTestSocket(
	t *testing.T,
	handler http.HandlerFunc,
) (
	sock string,
) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("/tmp", "handoff")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(tmpDir) })
	sock = filepath.Join(tmpDir, "h.sock")
	ln, err := net.Listen("unix", sock)
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	srv := &http.Server{Handler: handler}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	return sock
}

func TestRunHandoffDump_PrintsHandoff(
	t *testing.T,
) {
	sock := newHandoffTestSocket(t, func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/spaces/p1/threads/chat-1/handoff", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data":    map[string]any{"handoff": "X"},
		})
	})

	var out bytes.Buffer
	err := runHandoffDump("chat-1", "p1", "unix://"+sock, &out)
	require.NoError(t, err)
	require.Equal(t, "X", out.String())
}

func TestRunHandoffDump_DaemonError(
	t *testing.T,
) {
	sock := newHandoffTestSocket(t, func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   "agent chat not found",
		})
	})

	var out bytes.Buffer
	err := runHandoffDump("missing", "p1", "unix://"+sock, &out)
	require.Error(t, err)
	require.Contains(t, err.Error(), "agent chat not found")
	require.Empty(t, out.String())
}
