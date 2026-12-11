package file_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	fileroute "github.com/char2cs/crowbar/api/internal/api/route/capability/file"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

const (
	threadMount = "/v1/threads/:id"
	spaceMount  = "/v1/spaces/:id"
	threadURL   = "/v1/threads/t1/files"
	spaceURL    = "/v1/spaces/s1/files"
	refusedBody = `{"success":false,"code":"forbidden","error":"refused: lint: locked"}`
)

type fakeAccess struct {
	nodes []fileaccess.Node
	err   error
	calls []string
}

func (f *fakeAccess) Tree(
	_ context.Context,
	id string,
	dir string,
) (
	[]fileaccess.Node,
	error,
) {
	f.calls = append(f.calls, "tree "+id+" "+dir)
	return f.nodes, f.err
}

func (f *fakeAccess) Watch(
	_ context.Context,
	_ string,
	_ string,
) error {
	return nil
}

func (f *fakeAccess) Unwatch(
	_ string,
) {
}

func (f *fakeAccess) CreateFile(
	_ context.Context,
	id string,
	path string,
) error {
	f.calls = append(f.calls, "file "+id+" "+path)
	return f.err
}

func (f *fakeAccess) CreateDir(
	_ context.Context,
	id string,
	path string,
) error {
	f.calls = append(f.calls, "dir "+id+" "+path)
	return f.err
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
	fileroute.Register(engine.Group(threadMount), access, access, access)
	fileroute.Register(engine.Group(spaceMount), access, access, access)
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

func TestRegisterMountsBothScopes(t *testing.T) {
	t.Parallel()
	engine := newRouter(&fakeAccess{})

	for _, target := range []string{threadURL + "/tree", spaceURL + "/tree"} {
		require.Equal(t, http.StatusOK, send(engine, http.MethodGet, target, "").Code)
	}
	require.Equal(t, http.StatusNotFound, send(engine, http.MethodGet, "/v1/chats/c1/files/tree", "").Code)
}
