package session_test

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

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/session"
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
	group := engine.Group(mountPath)
	session.MountOpener(group, fake)
	session.MountObserver(group, fake)
	session.MountLifecycle(group, fake)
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

func TestOpenerRoutes(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "didOpen", method: http.MethodPost, path: "/didOpen", body: `{"path":"a.go","languageId":"go","text":"package a"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "didOpen without language", method: http.MethodPost, path: "/didOpen", body: `{"path":"a.go"}`, status: http.StatusBadRequest},
		{name: "didChange", method: http.MethodPost, path: "/didChange", body: `{"path":"a.go","text":"package b"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "didSave", method: http.MethodPost, path: "/didSave", body: `{"path":"a.go"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "didSave failure", method: http.MethodPost, path: "/didSave", body: `{"path":"a.go"}`, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
