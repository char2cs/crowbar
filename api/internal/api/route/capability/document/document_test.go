package document_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	documentroute "github.com/char2cs/crowbar/api/internal/api/route/capability/document"
	documentaccess "github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

const (
	contentURL  = "/v1/documents/content"
	refusedBody = `{"success":false,"code":"forbidden","error":"refused: lint: locked"}`
)

type fakeAccess struct {
	doc     documentview.Document
	ref     documentview.Ref
	version string
	err     error
	calls   []string
}

func (f *fakeAccess) Read(
	_ context.Context,
	target documentview.Ref,
	_ documentview.Transport,
) (
	documentview.Document,
	error,
) {
	f.calls = append(f.calls, "read "+string(target.Authority)+" "+target.ThreadID+" "+target.Path+spaceOf(target)+rowOf(target))
	return f.doc, f.err
}

func (f *fakeAccess) Write(
	_ context.Context,
	target documentview.Ref,
	change documentview.Change,
	_ documentview.Transport,
) (
	documentview.Revision,
	error,
) {
	f.calls = append(f.calls, "write "+string(target.Authority)+" "+target.ThreadID+" "+target.Path+" "+change.Content+" "+change.Encoding+baseOf(change)+spaceOf(target)+rowOf(target))
	return documentview.Revision{Ref: f.ref, Version: f.version}, f.err
}

func baseOf(change documentview.Change) string {
	if change.BaseVersion == "" {
		return ""
	}
	return " base=" + change.BaseVersion
}

func spaceOf(target documentview.Ref) string {
	if target.SpaceID == "" {
		return ""
	}
	return " space=" + target.SpaceID
}

func rowOf(
	target documentview.Ref,
) string {
	if target.FolderID == "" {
		return ""
	}
	return " folder=" + target.FolderID
}

func newRouter(fake *fakeAccess) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	documentroute.Register(engine.Group("/v1"), fake, fake)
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

type routeCase struct {
	name   string
	target string
	body   string
	fake   fakeAccess
	status int
	want   string
	calls  []string
}

func runCases(
	t *testing.T,
	method string,
	tests []routeCase,
) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, tc.run(method))
	}
}

func (tc routeCase) run(method string) func(*testing.T) {
	return func(t *testing.T) {
		t.Parallel()
		fake := tc.fake
		rec := send(newRouter(&fake), method, tc.target, tc.body)
		require.Equal(t, tc.status, rec.Code, rec.Body.String())
		if tc.want != "" {
			require.JSONEq(t, tc.want, rec.Body.String())
		}
		require.Equal(t, tc.calls, fake.calls)
	}
}

func TestBothAWorkspaceAndASpaceAreRefused(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	service := documentaccess.New(nil, nil, nil, nil, nil, "")
	documentroute.Register(engine.Group("/v1"), service, service)

	for _, rec := range []*httptest.ResponseRecorder{
		send(engine, http.MethodGet, contentURL+"?workspace=t1&space=s1&path=a", ""),
		send(engine, http.MethodPut, contentURL, `{"workspaceId":"t1","space":"s1","path":"a"}`),
	} {
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		require.Contains(t, rec.Body.String(), `"code":"invalid_argument"`)
	}
}

func TestRegisterMountsContentOnly(t *testing.T) {
	t.Parallel()
	engine := newRouter(&fakeAccess{})

	require.Equal(t, http.StatusOK, send(engine, http.MethodGet, contentURL+"?path=a", "").Code)
	require.Equal(t, http.StatusOK, send(engine, http.MethodPut, contentURL, `{"path":"a"}`).Code)
	require.Equal(t, http.StatusNotFound, send(engine, http.MethodGet, "/v0/documents/content?path=a", "").Code)
}
