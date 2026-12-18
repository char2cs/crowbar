package mcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	mcproute "github.com/char2cs/crowbar/api/internal/api/route/capability/runner/internal/mcp"
	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
)

const (
	mcpURL  = "/v1/runners/r1/mcp/crw_git"
	hookURL = "/v1/spaces/s1/runners/r1/hooks/claude/Stop"
	bearer  = "Bearer tok"
)

type fakeMCP struct {
	resp    mcpaccess.DispatchResponse
	err     error
	notices chan []byte
	entered chan struct{}
	park    bool
	got     []mcpaccess.DispatchRequest
}

func (f *fakeMCP) Runner(
	ctx context.Context,
	req mcpaccess.DispatchRequest,
) (
	mcpaccess.DispatchResponse,
	error,
) {
	f.got = append(f.got, req)
	if f.park {
		close(f.entered)
		<-ctx.Done()
		return mcpaccess.DispatchResponse{}, ctx.Err()
	}
	return f.resp, f.err
}

func (f *fakeMCP) Stream(
	_ context.Context,
	req mcpaccess.DispatchRequest,
) (
	<-chan []byte,
	error,
) {
	f.got = append(f.got, req)
	return f.notices, f.err
}

func newRouter(
	mcp mcproute.MCP,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	mcproute.Register(router.Group("/v1"), mcp)
	return router
}

func send(
	t *testing.T,
	router http.Handler,
	method string,
	url string,
	body string,
	headers map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
