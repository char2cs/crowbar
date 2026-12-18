package action_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext/internal/action"
	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeActions struct {
	result extui.ActionResult
	err    error
	got    extui.ActionRequest
	calls  int
}

func (f *fakeActions) Action(
	_ context.Context,
	req extui.ActionRequest,
) (
	extui.ActionResult,
	error,
) {
	f.got = req
	f.calls++
	return f.result, f.err
}

type harness struct {
	actions *fakeActions
	engine  *gin.Engine
}

func newHarness(
	t *testing.T,
) (
	h harness,
) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h = harness{actions: &fakeActions{}, engine: gin.New()}
	action.Register(h.engine.Group("/v1"), h.actions)
	return h
}

func (h harness) send(
	t *testing.T,
	method string,
	target string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.engine.ServeHTTP(rec, req)
	return rec
}

func TestActionRunsAndAnswersOnTheSameResponse(t *testing.T) {
	h := newHarness(t)
	h.actions.result = extui.ActionResult{Value: `{"ok":true}`}
	body := `{"id":"git.diff","values":{"path":"a.go"},"origin":"user","spaceId":"s1","folderId":"f1","threadId":"t1"}`
	rec := h.send(t, http.MethodPost, "/ext/git/action", body)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"value":"{\"ok\":true}"`)
	require.NotEmpty(t, h.actions.got.OperationID)
	h.actions.got.OperationID = ""
	require.Equal(t, extui.ActionRequest{
		Extension: "git",
		Action:    "git.diff",
		Values:    `{"path":"a.go"}`,
		Caller:    extui.Caller{Kind: extui.CallerDirect},
		SpaceID:   "s1",
		FolderID:  "f1",
		ThreadID:  "t1",
	}, h.actions.got)
}

func TestActionFailuresMapToProblems(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		body       string
		err        error
		wantStatus int
		wantBody   string
		wantCalls  int
	}{
		{name: "bad extension id", target: "/ext/Bad_Id/action", body: `{"id":"a","origin":"user"}`, wantStatus: http.StatusBadRequest, wantBody: "extension id"},
		{name: "malformed body", target: "/ext/git/action", body: `{`, wantStatus: http.StatusBadRequest, wantBody: "action body must be"},
		{name: "missing action id", target: "/ext/git/action", body: `{"origin":"user"}`, wantStatus: http.StatusBadRequest, wantBody: "action id is required"},
		{name: "missing origin", target: "/ext/git/action", body: `{"id":"a"}`, wantStatus: http.StatusBadRequest, wantBody: "must be page or user"},
		{name: "foreign page", target: "/ext/git/action", body: `{"id":"a","origin":"page"}`, err: problem.New(problem.Forbidden, "page of x may not call actions of git"), wantStatus: http.StatusForbidden, wantBody: "may not call", wantCalls: 1},
		{name: "needs approval", target: "/ext/git/action", body: `{"id":"a","origin":"user"}`, err: problem.New(problem.Forbidden, "Git needs approval in Settings › Extensions"), wantStatus: http.StatusForbidden, wantBody: "needs approval in Settings", wantCalls: 1},
		{name: "extension off", target: "/ext/git/action", body: `{"id":"a","origin":"user"}`, err: problem.New(problem.Conflict, "Git is off"), wantStatus: http.StatusConflict, wantBody: "Git is off", wantCalls: 1},
		{name: "unexpected failure", target: "/ext/git/action", body: `{"id":"a","origin":"user"}`, err: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			h.actions.err = tt.err
			rec := h.send(t, http.MethodPost, tt.target, tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantCalls, h.actions.calls)
		})
	}
}

func TestActionOperationIdIsTheIdempotencyKey(t *testing.T) {
	h := newHarness(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/ext/git/action", strings.NewReader(`{"id":"git.discard","origin":"user"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "5b6e4a0e-6a43-4b7b-9a53-0a1b2c3d4e5f")
	rec := httptest.NewRecorder()

	h.engine.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "5b6e4a0e-6a43-4b7b-9a53-0a1b2c3d4e5f", h.actions.got.OperationID)
}

func TestActionReturnsTheFollowUpOnlyToAUserOrigin(t *testing.T) {
	tests := []struct {
		name     string
		origin   string
		wantCode int
		wantThen string
	}{
		{name: "user origin", origin: "user", wantCode: http.StatusOK, wantThen: `"then":{"kind":"open-thread","thread":"t9"}`},
		{name: "page origin", origin: "page", wantCode: http.StatusOK},
		{name: "event origin", origin: "event", wantCode: http.StatusBadRequest},
		{name: "timer origin", origin: "timer", wantCode: http.StatusBadRequest},
		{name: "agent origin", origin: "agent", wantCode: http.StatusBadRequest},
		{name: "modal origin", origin: "modal", wantCode: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			h.actions.result = extui.ActionResult{Value: `{}`, Then: &model.ActionFollowUp{Kind: "open-thread", Thread: "t9"}}
			rec := h.send(t, http.MethodPost, "/ext/git/action", `{"id":"git.diff","origin":"`+tt.origin+`"}`)
			require.Equal(t, tt.wantCode, rec.Code)
			requireThen(t, rec, tt.wantThen)
		})
	}
}

func requireThen(
	t *testing.T,
	rec *httptest.ResponseRecorder,
	want string,
) {
	t.Helper()
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		return
	}
	if want == "" {
		require.NotContains(t, body, `"then"`)
		return
	}
	require.Contains(t, body, want)
}
