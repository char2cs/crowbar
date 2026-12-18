package navigate_test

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

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/navigate"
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

func (f *fakeAccess) Completion(
	_ context.Context,
	threadID string,
	filePath string,
	_ domlsp.Position,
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
	_ domlsp.Position,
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
	_ domlsp.Position,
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
	_ domlsp.Position,
) (
	[]domlsp.Location,
	error,
) {
	f.note(threadID, filePath)
	return f.locs, f.err
}

func (f *fakeAccess) References(
	_ context.Context,
	threadID string,
	filePath string,
	_ domlsp.Position,
) (
	[]domlsp.Location,
	error,
) {
	f.note(threadID, filePath)
	return f.locs, f.err
}

func (f *fakeAccess) Rename(
	_ context.Context,
	threadID string,
	filePath string,
	_ domlsp.Position,
	_ string,
) (
	domlsp.WorkspaceEdit,
	error,
) {
	f.note(threadID, filePath)
	return f.edit, f.err
}

func newEngine(fake *fakeAccess) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	group := engine.Group(mountPath)
	navigate.MountAssistant(group, fake)
	navigate.MountNavigator(group, fake)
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

const positionBody = `{"path":"a.go","position":{"line":1,"character":2}}`

func TestAssistantRoutes(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"items":[]}`)
	runRoutes(t, []routeCase{
		{name: "completion", method: http.MethodPost, path: "/completion", body: positionBody, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"items":[]}`},
		{name: "hover", method: http.MethodPost, path: "/hover", body: positionBody, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"items":[]}`},
		{name: "signatureHelp", method: http.MethodPost, path: "/signatureHelp", body: positionBody, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"items":[]}`},
		{name: "empty result is null", method: http.MethodPost, path: "/hover", body: positionBody, status: http.StatusOK, data: "null"},
		{name: "access failure", method: http.MethodPost, path: "/completion", body: positionBody, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
