package relay_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/relay"
	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const target = "/relays/r1/mcp/crw_git"

type fakeAccess struct {
	resp mcpaccess.DispatchResponse
	err  error
	got  *[]mcpaccess.DispatchRequest
}

type relayCase struct {
	name   string
	body   string
	resp   mcpaccess.DispatchResponse
	err    error
	status int
	want   string
	calls  []mcpaccess.DispatchRequest
}

func (f fakeAccess) Relay(
	_ context.Context,
	req mcpaccess.DispatchRequest,
) (
	mcpaccess.DispatchResponse,
	error,
) {
	*f.got = append(*f.got, req)
	return f.resp, f.err
}

func call(
	token string,
	rpc string,
) []mcpaccess.DispatchRequest {
	return []mcpaccess.DispatchRequest{{Token: token, Server: "crw_git", Body: []byte(rpc)}}
}

func runRelayCase(
	t *testing.T,
	tc relayCase,
) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var got []mcpaccess.DispatchRequest
	router := gin.New()
	relay.Register(&router.RouterGroup, fakeAccess{resp: tc.resp, err: tc.err, got: &got})
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, target, strings.NewReader(tc.body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	require.Equal(t, tc.status, rec.Code)
	if tc.want != "" {
		require.JSONEq(t, tc.want, rec.Body.String())
	}
	require.Equal(t, tc.calls, got)
}

func TestRelayRoute(t *testing.T) {
	t.Parallel()
	cases := []relayCase{
		{
			name:   "reply is wrapped in the envelope",
			body:   `{"token":"tok","rpc":{"id":1}}`,
			resp:   mcpaccess.DispatchResponse{Body: []byte(`{"id":1,"result":{}}`), Send: true},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"rpc":{"id":1,"result":{}}}}`,
			calls:  call("tok", `{"id":1}`),
		},
		{
			name:   "notification answers no content",
			body:   `{"token":"tok","rpc":{"method":"notifications/initialized"}}`,
			status: http.StatusNoContent,
			calls:  call("tok", `{"method":"notifications/initialized"}`),
		},
		{
			name:   "empty rpc is rejected",
			body:   `{"token":"tok"}`,
			status: http.StatusBadRequest,
		},
		{
			name:   "malformed body is rejected",
			body:   `{`,
			status: http.StatusBadRequest,
		},
		{
			name:   "bad token is unauthorized",
			body:   `{"token":"bad","rpc":{"id":1}}`,
			err:    fmt.Errorf("mcp: verify relay: %w", mcpaccess.ErrUnauthorized),
			status: http.StatusUnauthorized,
			calls:  call("bad", `{"id":1}`),
		},
		{
			name:   "unlisted server is not found",
			body:   `{"token":"tok","rpc":{"id":1}}`,
			err:    problem.New(problem.NotFound, "server not found"),
			status: http.StatusNotFound,
			calls:  call("tok", `{"id":1}`),
		},
		{
			name:   "unknown error is internal",
			body:   `{"token":"tok","rpc":{"id":1}}`,
			err:    errors.New("boom"),
			status: http.StatusInternalServerError,
			calls:  call("tok", `{"id":1}`),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runRelayCase(t, tc)
		})
	}
}
