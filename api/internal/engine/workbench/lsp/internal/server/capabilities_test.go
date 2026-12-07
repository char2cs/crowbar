package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_InitializeDeclaresEditorCapabilities(t *testing.T) {
	srv, fake := newTestServer(t)

	go func() { _ = srv.Initialize(context.Background(), "/repo") }()
	req := <-fake.gotReq

	var params struct {
		Capabilities struct {
			TextDocument map[string]json.RawMessage `json:"textDocument"`
		} `json:"capabilities"`
	}
	require.NoError(t, json.Unmarshal(req.Params, &params))
	for _, feature := range []string{
		"hover", "completion", "signatureHelp", "documentSymbol", "codeAction", "codeLens",
		"formatting", "rename", "references", "definition", "semanticTokens",
	} {
		assert.Contains(t, params.Capabilities.TextDocument, feature)
	}
	assert.Contains(t,
		string(params.Capabilities.TextDocument["codeAction"]), "codeActionLiteralSupport")
	fake.respond(req.ID, map[string]any{})
}

func TestServer_HandshakeWithAnOddExecuteCommandProviderStartsWithNoCommands(t *testing.T) {
	srv, fake := newTestServer(t)

	done := make(chan error, 1)
	go func() { done <- srv.Initialize(context.Background(), "/repo") }()
	req := <-fake.gotReq
	fake.respond(req.ID, map[string]any{"capabilities": map[string]any{
		"semanticTokensProvider": map[string]any{
			"legend": map[string]any{"tokenTypes": []string{"type"}, "tokenModifiers": []string{}},
			"full":   true,
		},
		"executeCommandProvider": map[string]any{"commands": "gopls.tidy"},
	}})

	require.NoError(t, <-done)
	assert.False(t, srv.CanExecute("gopls.tidy"))
	assert.True(t, srv.SemanticTokens().Full())
}

func TestServer_HandshakeRejectsAnUndecodableResult(t *testing.T) {
	srv, fake := newTestServer(t)

	done := make(chan error, 1)
	go func() { done <- srv.Initialize(context.Background(), "/repo") }()
	req := <-fake.gotReq
	fake.respond(req.ID, "not an object")

	require.ErrorContains(t, <-done, "initialize result")
}

func TestServer_HandshakeRecordsServerFeaturesAndSendsInitOptions(t *testing.T) {
	srv, fake := newTestServer(t)
	srv.initOptions = map[string]any{"semanticTokens": true}

	done := make(chan error, 1)
	go func() { done <- srv.Initialize(context.Background(), "/repo") }()
	req := <-fake.gotReq
	assert.Contains(t, string(req.Params), `"initializationOptions":{"semanticTokens":true}`)

	fake.respond(req.ID, map[string]any{"capabilities": map[string]any{
		"semanticTokensProvider": map[string]any{
			"legend": map[string]any{"tokenTypes": []string{"type"}, "tokenModifiers": []string{}},
			"full":   map[string]any{"delta": true},
		},
		"executeCommandProvider": map[string]any{"commands": []string{"gopls.tidy"}},
	}})
	<-fake.gotNotif
	require.NoError(t, <-done)

	support := srv.SemanticTokens()
	assert.True(t, support.Full())
	assert.True(t, support.Delta())
	assert.False(t, support.Range())
	assert.True(t, srv.CanExecute("gopls.tidy"))
	assert.False(t, srv.CanExecute("editor.action.showReferences"))
}
