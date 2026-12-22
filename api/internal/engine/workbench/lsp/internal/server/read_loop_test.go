package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/protocol"
)

func TestServer_DiagnosticsCallback(t *testing.T) {
	srv, fake := newTestServer(t)

	got := make(chan lsp.DiagnosticsEvent, 1)
	srv.OnDiagnostics(func(ev lsp.DiagnosticsEvent) {
		got <- ev
	})

	fake.pushDiagnostics("file:///main.go", []map[string]any{
		{
			"range": map[string]any{
				"start": map[string]any{"line": 1, "character": 2},
				"end":   map[string]any{"line": 1, "character": 5},
			},
			"severity": 1,
			"message":  "boom",
			"source":   "gopls",
		},
	})

	ev := <-got
	require.Len(t, ev.Diagnostics, 1)
	assert.Equal(t, "/main.go", ev.Diagnostics[0].FilePath)
	assert.Equal(t, "error", ev.Diagnostics[0].Severity)
	assert.Equal(t, "boom", ev.Diagnostics[0].Message)
}

func TestServer_DispatchIgnoresMalformedAndUnknownID(t *testing.T) {
	srv, fake := newTestServer(t)

	require.NoError(t, protocol.WriteMessage(fake.conn, []byte("not json")))

	id := 9999
	resp := protocol.Response{JSONRPC: jsonRPCVersion, ID: &id, Result: json.RawMessage(`{}`)}
	out, _ := json.Marshal(resp)
	require.NoError(t, protocol.WriteMessage(fake.conn, out))

	done := make(chan json.RawMessage, 1)
	go func() {
		raw, _ := srv.Request(context.Background(), "ping", nil)
		done <- raw
	}()
	req := <-fake.gotReq
	fake.respond(req.ID, map[string]any{"pong": true})
	got := <-done
	assert.JSONEq(t, `{"pong":true}`, string(got))
}

func TestServer_DiagnosticsIgnoredWithoutCallback(t *testing.T) {
	srv, fake := newTestServer(t)

	fake.pushDiagnostics("file:///x.go", []map[string]any{{"severity": 1, "message": "m"}})

	srv.OnDiagnostics(func(lsp.DiagnosticsEvent) {})
	resp := protocol.Response{
		JSONRPC: jsonRPCVersion,
		Method:  "textDocument/publishDiagnostics",
		Params:  json.RawMessage(`not json`),
	}
	out, _ := json.Marshal(resp)
	require.NoError(t, protocol.WriteMessage(fake.conn, out))

	done := make(chan json.RawMessage, 1)
	go func() {
		raw, _ := srv.Request(context.Background(), "ping", nil)
		done <- raw
	}()
	req := <-fake.gotReq
	fake.respond(req.ID, map[string]any{"ok": 1})
	<-done
}

func TestServer_EmptyDiagnosticsDeliversEmptyBatch(t *testing.T) {
	srv, fake := newTestServer(t)
	got := make(chan lsp.DiagnosticsEvent, 1)
	srv.OnDiagnostics(func(ev lsp.DiagnosticsEvent) { got <- ev })

	fake.pushDiagnostics("file:///x.go", nil)

	ev := <-got
	assert.Empty(t, ev.Diagnostics)
}
