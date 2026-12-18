package structure_test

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

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/structure"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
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
	locs     []domlsp.Location
	edit     domlsp.WorkspaceEdit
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

func (f *fakeAccess) CodeAction(
	_ context.Context,
	threadID string,
	filePath string,
	_ domlsp.Range,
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
	_ domlsp.Range,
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

func newEngine(fake *fakeAccess) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	group := engine.Group(mountPath)
	structure.MountActions(group, fake)
	structure.MountOutline(group, fake)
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

func TestOutlineRoutes(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"data":[1,2]}`)
	runRoutes(t, []routeCase{
		{name: "semanticTokens", method: http.MethodPost, path: "/semanticTokens", body: `{"path":"a.go","previousResultId":"r1"}`, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"data":[1,2]}`},
		{name: "semanticTokens without path", method: http.MethodPost, path: "/semanticTokens", body: `{"previousResultId":"r1"}`, status: http.StatusBadRequest},
		{name: "semanticTokensRange", method: http.MethodPost, path: "/semanticTokensRange", body: `{"path":"a.go","range":{}}`, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"data":[1,2]}`},
		{name: "documentSymbol", method: http.MethodPost, path: "/documentSymbol", body: `{"path":"a.go"}`, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"data":[1,2]}`},
		{name: "documentSymbol failure", method: http.MethodPost, path: "/documentSymbol", body: `{"path":"a.go"}`, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
