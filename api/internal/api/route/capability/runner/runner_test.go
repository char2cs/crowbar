package runner_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/runner"
	hookaccess "github.com/char2cs/crowbar/api/internal/app/access/hook"
	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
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

type fakeHooks struct {
	reply hookview.ReplyView
	err   error
	got   []hookaccess.Request
}

func (f *fakeHooks) Handle(
	_ context.Context,
	req hookaccess.Request,
) (
	hookview.ReplyView,
	error,
) {
	f.got = append(f.got, req)
	return f.reply, f.err
}

type fakeAnswers struct {
	held   bool
	stdout []byte
	err    error
	asked  []string
}

func (f *fakeAnswers) Holds(
	_ string,
) bool {
	return f.held
}

func (f *fakeAnswers) Await(
	_ context.Context,
	askID string,
) (
	hookview.AnswerView,
	error,
) {
	f.asked = append(f.asked, askID)
	return hookview.AnswerView{Stdout: f.stdout}, f.err
}

func newRouter(
	mcp runner.MCP,
	hooks runner.Hooks,
	answers runner.Answers,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	runner.Register(router.Group("/v1"), mcp, hooks, answers)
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

func TestRegister_MountsBothRunnerRoutes(t *testing.T) {
	tests := []struct {
		name   string
		method string
		url    string
		header map[string]string
		want   int
	}{
		{"mcp post", http.MethodPost, mcpURL, map[string]string{"Authorization": bearer}, http.StatusAccepted},
		{"hook post", http.MethodPost, hookURL, map[string]string{"X-Crowbar-Runner-Token": "tok"}, http.StatusOK},
		{"unmounted mcp delete", http.MethodDelete, mcpURL, nil, http.StatusNotFound},
		{"v0 alias is gone", http.MethodPost, "/v0/runners/r1/mcp/crw", nil, http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newRouter(&fakeMCP{}, &fakeHooks{}, &fakeAnswers{})

			rec := send(t, router, tc.method, tc.url, `{"jsonrpc":"2.0"}`, tc.header)

			assert.Equal(t, tc.want, rec.Code)
		})
	}
}
