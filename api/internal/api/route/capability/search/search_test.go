package search_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	searchroute "github.com/char2cs/crowbar/api/internal/api/route/capability/search"
	"github.com/char2cs/crowbar/api/internal/app/model/searchview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	mountPath = "/v1/threads/:id"
	threadURL = "/v1/threads/t1"
	threadID  = "t1"
)

type fakeAccess struct {
	threadID    string
	searchReq   searchview.RequestView
	replaceReq  searchview.ReplaceRequestView
	searchResp  searchview.ResultView
	err         error
	searchCalls int
}

func (f *fakeAccess) Search(
	_ context.Context,
	thread string,
	req searchview.RequestView,
) (
	searchview.ResultView,
	error,
) {
	f.threadID = thread
	f.searchReq = req
	f.searchCalls++
	return f.searchResp, f.err
}

func (f *fakeAccess) Replace(
	_ context.Context,
	thread string,
	req searchview.ReplaceRequestView,
) error {
	f.threadID = thread
	f.replaceReq = req
	return f.err
}

func newRouter(access *fakeAccess) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	searchroute.Register(engine.Group(mountPath), access)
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

func TestSearchRoute(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		body   string
		access fakeAccess
		status int
		want   string
		errMsg string
	}{
		{
			name:   "results",
			body:   `{"query":"fmt"}`,
			access: fakeAccess{searchResp: searchview.ResultView{Truncated: true}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"results":null,"truncated":true}}`,
		},
		{
			name:   "query is required",
			body:   `{"caseSensitive":true}`,
			status: http.StatusBadRequest,
			errMsg: "query is required",
		},
		{
			name:   "malformed body",
			body:   `{`,
			status: http.StatusBadRequest,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			access := tc.access
			rec := send(newRouter(&access), http.MethodPost, threadURL+"/search", tc.body)
			requireResponse(t, rec, tc.status, tc.want, tc.errMsg)
		})
	}
}

func requireResponse(
	t *testing.T,
	rec *httptest.ResponseRecorder,
	status int,
	want string,
	errMsg string,
) {
	t.Helper()
	require.Equal(t, status, rec.Code, rec.Body.String())
	if want != "" {
		require.JSONEq(t, want, rec.Body.String())
	}
	if errMsg != "" {
		require.Contains(t, rec.Body.String(), errMsg)
	}
}

func TestSearchRouteNotCalledWithoutQuery(t *testing.T) {
	t.Parallel()
	access := &fakeAccess{}
	rec := send(newRouter(access), http.MethodPost, threadURL+"/search", `{}`)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Zero(t, access.searchCalls)
}

func TestReplaceRoute(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		body   string
		access fakeAccess
		status int
		errMsg string
	}{
		{
			name:   "replaces",
			body:   `{"query":"fmt","replacement":"log"}`,
			status: http.StatusOK,
		},
		{
			name:   "malformed body",
			body:   `{`,
			status: http.StatusBadRequest,
		},
		{
			name:   "refused write keeps its status",
			body:   `{"query":"fmt"}`,
			access: fakeAccess{err: problem.New(problem.Locked, "workspace locked")},
			status: http.StatusConflict,
			errMsg: "workspace locked",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			access := tc.access
			rec := send(newRouter(&access), http.MethodPost, threadURL+"/search/replace", tc.body)
			requireResponse(t, rec, tc.status, "", tc.errMsg)
			require.Equal(t, tc.status == http.StatusOK, rec.Body.String() == "")
		})
	}
}

func TestRegisterMountsOnlyThreadScopedSearchRoutes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		method string
		target string
		status int
	}{
		{name: "search", method: http.MethodPost, target: threadURL + "/search", status: http.StatusOK},
		{name: "replace", method: http.MethodPost, target: threadURL + "/search/replace", status: http.StatusOK},
		{name: "search needs POST", method: http.MethodGet, target: threadURL + "/search", status: http.StatusNotFound},
		{name: "no workspace route", method: http.MethodPost, target: "/v0/chats/t1/search", status: http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := send(newRouter(&fakeAccess{}), tc.method, tc.target, `{"query":"fmt"}`)
			require.Equal(t, tc.status, rec.Code, rec.Body.String())
		})
	}
}

func TestRoutesPassThreadIDFromPath(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		target string
	}{
		{name: "search", target: threadURL + "/search"},
		{name: "replace", target: threadURL + "/search/replace"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			access := &fakeAccess{}
			rec := send(newRouter(access), http.MethodPost, tc.target, `{"query":"fmt"}`)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, threadID, access.threadID)
		})
	}
}
