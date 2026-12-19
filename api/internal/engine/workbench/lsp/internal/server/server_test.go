package server

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

const (
	goplsBinary  = "gopls"
	goplsTimeout = 25 * time.Second
	sourceName   = "main.go"
	moduleFile   = "module crowbar.test/smoke\n\ngo 1.21\n"
	sourceText   = "package main\n\ntype Greeting string\n\nfunc Hello() Greeting {\n\treturn Greeting(\"hello\")\n}\n\nfunc main() {}\n"
	tokenStride  = 5
	typeOffset   = 3
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("CROWBAR_LSP_HELPER") != "1" {
		t.Skip("helper process: not invoked directly")
	}
	r := bufio.NewReader(os.Stdin)
	payload, err := protocol.ReadMessage(r)
	if err != nil {
		os.Exit(1)
	}
	var req protocol.Request
	_ = json.Unmarshal(payload, &req)

	resp := protocol.Response{
		JSONRPC: "2.0",
		ID:      &req.ID,
		Result:  json.RawMessage(`{"ok":true}`),
	}
	out, _ := json.Marshal(resp)
	_ = protocol.WriteMessage(os.Stdout, out)
	os.Exit(0)
}

func TestServer_NewSpawnsRealProcess(t *testing.T) {
	t.Setenv("CROWBAR_LSP_HELPER", "1")

	srv, err := New(
		context.Background(),
		os.Args[0],
		[]string{"-test.run=TestHelperProcess"},
		"",
		nil,
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = srv.Close() })

	raw, err := srv.Request(context.Background(), "textDocument/hover", map[string]any{"x": 1})
	require.NoError(t, err)
	assert.JSONEq(t, `{"ok":true}`, string(raw))
}

func TestServer_NewFailsOnBadCommand(t *testing.T) {
	_, err := New(context.Background(), "this-binary-does-not-exist-crowbar", nil, "", nil)
	require.Error(t, err)
}

func startGopls(
	t *testing.T,
) (
	srv *Session,
	ctx context.Context,
	root string,
) {
	t.Helper()
	if _, err := exec.LookPath(goplsBinary); err != nil {
		t.Skipf("%s not found in PATH: %v", goplsBinary, err)
	}
	root = t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte(moduleFile), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, sourceName), []byte(sourceText), 0o600))

	ctx, cancel := context.WithTimeout(context.Background(), goplsTimeout)
	t.Cleanup(cancel)

	srv, err := New(ctx, goplsBinary, []string{}, root, map[string]any{"semanticTokens": true})
	require.NoError(t, err)
	t.Cleanup(func() { _ = srv.Close() })
	require.NoError(t, srv.Initialize(ctx, root))
	return srv, ctx, root
}

func openSource(
	ctx context.Context,
	t *testing.T,
	srv *Session,
	root string,
) string {
	t.Helper()
	fileURI := "file://" + filepath.Join(root, sourceName)
	params := map[string]any{
		"textDocument": map[string]any{
			"uri":        fileURI,
			"languageId": "go",
			"version":    1,
			"text":       sourceText,
		},
	}
	require.NoError(t, srv.Notify(ctx, "textDocument/didOpen", params))
	return fileURI
}

func TestServer_RealGoplsDocumentSymbols(t *testing.T) {
	srv, ctx, root := startGopls(t)
	fileURI := openSource(ctx, t, srv, root)

	raw, err := srv.Request(ctx, "textDocument/documentSymbol", map[string]any{
		"textDocument": map[string]any{"uri": fileURI},
	})
	require.NoError(t, err)

	var symbols []struct {
		Name string `json:"name"`
	}
	require.NoError(t, json.Unmarshal(raw, &symbols))
	names := make([]string, 0, len(symbols))
	for _, symbol := range symbols {
		names = append(names, symbol.Name)
	}
	assert.Contains(t, names, "Hello")
	assert.Contains(t, names, "Greeting")
}

func TestServer_RealGoplsSemanticTokens(t *testing.T) {
	srv, ctx, root := startGopls(t)
	support := srv.SemanticTokens()
	require.True(t, support.Full())
	fileURI := openSource(ctx, t, srv, root)

	raw, err := srv.Request(ctx, "textDocument/semanticTokens/full", map[string]any{
		"textDocument": map[string]any{"uri": fileURI},
	})
	require.NoError(t, err)
	remapped, err := support.Remap(raw)
	require.NoError(t, err)

	var tokens struct {
		Data []uint32 `json:"data"`
	}
	require.NoError(t, json.Unmarshal(remapped, &tokens))
	require.NotEmpty(t, tokens.Data)
	types := map[string]bool{}
	for i := typeOffset; i < len(tokens.Data); i += tokenStride {
		if int(tokens.Data[i]) < len(semtok.TokenTypes()) {
			types[semtok.TokenTypes()[tokens.Data[i]]] = true
		}
	}
	assert.True(t, types["function"])
	assert.True(t, types["type"])
}
