package lsp_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	lsproute "github.com/char2cs/crowbar/api/internal/api/route/capability/lsp"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

const (
	mountPath = "/v1/threads/:id/lsp"
	threadURL = "/v1/threads/t1/lsp"
	threadID  = "t1"
)

var errBoom = errors.New("boom")

type fakeAccess struct {
	threadID string
	filePath string
	raw      json.RawMessage
	locs     []span.Location
	edit     edit.WorkspaceEdit
	result   domlsp.CommandResult
	status   domlsp.ServerStatus
	diags    []domlsp.Diagnostic
	err      error
}

func (f *fakeAccess) note(
	threadID string,
	filePath string,
) {
	f.threadID = threadID
	f.filePath = filePath
}

func (f *fakeAccess) Completion(
	_ context.Context,
	threadID string,
	filePath string,
	_ span.Position,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) Hover(
	_ context.Context,
	threadID string,
	filePath string,
	_ span.Position,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) SignatureHelp(
	_ context.Context,
	threadID string,
	filePath string,
	_ span.Position,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) Definition(
	_ context.Context,
	threadID string,
	filePath string,
	_ span.Position,
) (
	[]span.Location,
	error,
) {
	f.note(threadID, filePath)
	return f.locs, f.err
}

func (f *fakeAccess) References(
	_ context.Context,
	threadID string,
	filePath string,
	_ span.Position,
) (
	[]span.Location,
	error,
) {
	f.note(threadID, filePath)
	return f.locs, f.err
}

func (f *fakeAccess) Rename(
	_ context.Context,
	threadID string,
	filePath string,
	_ span.Position,
	_ string,
) (
	edit.WorkspaceEdit,
	error,
) {
	f.note(threadID, filePath)
	return f.edit, f.err
}

func (f *fakeAccess) CodeAction(
	_ context.Context,
	threadID string,
	filePath string,
	_ span.Range,
	_ json.RawMessage,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) CodeLens(
	_ context.Context,
	threadID string,
	filePath string,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) CodeLensResolve(
	_ context.Context,
	threadID string,
	filePath string,
	_ json.RawMessage,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) SemanticTokens(
	_ context.Context,
	threadID string,
	filePath string,
	_ string,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) SemanticTokensRange(
	_ context.Context,
	threadID string,
	filePath string,
	_ span.Range,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) DocumentSymbol(
	_ context.Context,
	threadID string,
	filePath string,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) ExecuteCommand(
	_ context.Context,
	threadID string,
	filePath string,
	_ string,
	_ json.RawMessage,
) (
	domlsp.CommandResult,
	error,
) {
	f.note(threadID, filePath)
	return f.result, f.err
}

func (f *fakeAccess) Formatting(
	_ context.Context,
	threadID string,
	filePath string,
	_ domlsp.FormattingOptions,
) (
	json.RawMessage,
	error,
) {
	f.note(threadID, filePath)
	return f.raw, f.err
}

func (f *fakeAccess) DidOpen(
	_ context.Context,
	threadID string,
	filePath string,
	_ string,
	_ string,
) error {
	f.note(threadID, filePath)
	return f.err
}

func (f *fakeAccess) DidChange(
	_ context.Context,
	threadID string,
	filePath string,
	_ string,
) error {
	f.note(threadID, filePath)
	return f.err
}

func (f *fakeAccess) DidSave(
	_ context.Context,
	threadID string,
	filePath string,
) error {
	f.note(threadID, filePath)
	return f.err
}

func (f *fakeAccess) DidClose(
	_ context.Context,
	threadID string,
	filePath string,
) error {
	f.note(threadID, filePath)
	return f.err
}

func (f *fakeAccess) Diagnostics(
	_ context.Context,
	threadID string,
) (
	[]domlsp.Diagnostic,
	error,
) {
	f.note(threadID, "")
	return f.diags, f.err
}

func (f *fakeAccess) Status(
	_ context.Context,
	threadID string,
	filePath string,
) (
	domlsp.ServerStatus,
	error,
) {
	f.note(threadID, filePath)
	return f.status, f.err
}

func (f *fakeAccess) Restart(
	_ context.Context,
	threadID string,
	filePath string,
) (
	domlsp.ServerStatus,
	error,
) {
	f.note(threadID, filePath)
	return f.status, f.err
}

func newEngine(fake *fakeAccess) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	lsproute.Register(
		engine.Group(mountPath),
		fake,
		fake,
		fake,
		fake,
		fake,
		fake,
		fake,
		fake,
	)
	return engine
}

func send(
	engine *gin.Engine,
	method string,
	target string,
	body string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func mustJSON(
	t *testing.T,
	value any,
) string {
	t.Helper()
	raw, err := json.Marshal(value)
	require.NoError(t, err)
	return string(raw)
}

type routeCase struct {
	name   string
	method string
	path   string
	body   string
	fake   fakeAccess
	status int
	data   string
}

func runRoutes(
	t *testing.T,
	cases []routeCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runRoute(t, tc)
		})
	}
}

func runRoute(
	t *testing.T,
	tc routeCase,
) {
	t.Helper()
	fake := tc.fake
	rec := send(newEngine(&fake), tc.method, threadURL+tc.path, tc.body)
	require.Equal(t, tc.status, rec.Code, rec.Body.String())
	if tc.status != http.StatusOK {
		require.Contains(t, rec.Body.String(), `"success":false`)
		return
	}
	require.JSONEq(t, `{"success":true,"data":`+tc.data+`}`, rec.Body.String())
	require.Equal(t, threadID, fake.threadID)
}

func TestRegisterMountsEveryLSPRoute(t *testing.T) {
	t.Parallel()
	routes := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"completion", http.MethodPost, "/completion", `{"path":"a.go"}`},
		{"hover", http.MethodPost, "/hover", `{"path":"a.go"}`},
		{"signatureHelp", http.MethodPost, "/signatureHelp", `{"path":"a.go"}`},
		{"definition", http.MethodPost, "/definition", `{"path":"a.go"}`},
		{"references", http.MethodPost, "/references", `{"path":"a.go"}`},
		{"rename", http.MethodPost, "/rename", `{"path":"a.go","newName":"b"}`},
		{"codeAction", http.MethodPost, "/codeAction", `{"path":"a.go"}`},
		{"codeLens", http.MethodPost, "/codeLens", `{"path":"a.go"}`},
		{"codeLensResolve", http.MethodPost, "/codeLensResolve", `{"path":"a.go","lens":{}}`},
		{"semanticTokens", http.MethodPost, "/semanticTokens", `{"path":"a.go"}`},
		{"semanticTokensRange", http.MethodPost, "/semanticTokensRange", `{"path":"a.go"}`},
		{"documentSymbol", http.MethodPost, "/documentSymbol", `{"path":"a.go"}`},
		{"executeCommand", http.MethodPost, "/executeCommand", `{"path":"a.go","command":"c"}`},
		{"formatting", http.MethodPost, "/formatting", `{"path":"a.go"}`},
		{"didOpen", http.MethodPost, "/didOpen", `{"path":"a.go","languageId":"go"}`},
		{"didChange", http.MethodPost, "/didChange", `{"path":"a.go"}`},
		{"didSave", http.MethodPost, "/didSave", `{"path":"a.go"}`},
		{"didClose", http.MethodPost, "/didClose", `{"path":"a.go"}`},
		{"diagnostics", http.MethodGet, "/diagnostics", ""},
		{"status", http.MethodGet, "/status?path=a.go", ""},
		{"restart", http.MethodPost, "/restart", `{"path":"a.go"}`},
	}
	for _, tc := range routes {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeAccess{}
			rec := send(newEngine(fake), tc.method, threadURL+tc.path, tc.body)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, threadID, fake.threadID)
		})
	}
}

func TestRegisterOmitsBlameRoute(t *testing.T) {
	t.Parallel()
	fake := &fakeAccess{}
	rec := send(newEngine(fake), http.MethodGet, threadURL+"/blame?path=a.go", "")
	require.Equal(t, http.StatusNotFound, rec.Code)
}
