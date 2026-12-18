package change_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/file/internal/change"
)

const (
	threadMount = "/v1/threads/:id"
	spaceMount  = "/v1/spaces/:id"
	threadURL   = "/v1/threads/t1/files"
	spaceURL    = "/v1/spaces/s1/files"
	refusedBody = `{"success":false,"code":"forbidden","error":"refused: lint: locked"}`
)

type fakeAccess struct {
	err   error
	calls []string
}

func (f *fakeAccess) Copy(
	_ context.Context,
	id string,
	source string,
	dest string,
) error {
	f.calls = append(f.calls, "copy "+id+" "+source+" "+dest)
	return f.err
}

func (f *fakeAccess) Rename(
	_ context.Context,
	id string,
	oldPath string,
	newPath string,
) error {
	f.calls = append(f.calls, "rename "+id+" "+oldPath+" "+newPath)
	return f.err
}

func (f *fakeAccess) Delete(
	_ context.Context,
	id string,
	path string,
) error {
	f.calls = append(f.calls, "delete "+id+" "+path)
	return f.err
}

func newRouter(access *fakeAccess) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	change.Register(engine.Group(threadMount), access)
	change.Register(engine.Group(spaceMount), access)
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
	access fakeAccess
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
		access := tc.access
		rec := send(newRouter(&access), method, tc.target, tc.body)
		require.Equal(t, tc.status, rec.Code, rec.Body.String())
		if tc.want != "" {
			require.JSONEq(t, tc.want, rec.Body.String())
		}
		require.Equal(t, tc.calls, access.calls)
	}
}
