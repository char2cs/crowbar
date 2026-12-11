package runner_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
)

func TestPostMCP_AnswersPerResponse(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		access      *fakeMCP
		wantStatus  int
		wantBody    string
		wantSession string
	}{
		{
			name:        "initialize assigns the session",
			body:        `{"method":"initialize"}`,
			access:      &fakeMCP{resp: mcpaccess.DispatchResponse{Body: []byte(`{"id":1}`), SessionID: "sess-1", Send: true}},
			wantStatus:  http.StatusOK,
			wantBody:    `{"id":1}`,
			wantSession: "sess-1",
		},
		{
			name:       "notification is accepted without a body",
			body:       `{"method":"notifications/initialized"}`,
			access:     &fakeMCP{},
			wantStatus: http.StatusAccepted,
		},
		{
			name:       "empty body is refused",
			access:     &fakeMCP{},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"success":false,"error":"body must carry a json-rpc message","code":"invalid_argument"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newRouter(tc.access, &fakeHooks{}, &fakeAnswers{})

			rec := send(t, router, http.MethodPost, mcpURL, tc.body, map[string]string{"Authorization": bearer})

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.Equal(t, tc.wantSession, rec.Header().Get("Mcp-Session-Id"))
			assert.Equal(t, tc.wantBody, rec.Body.String())
		})
	}
}

func TestPostMCP_ForwardsTheRawBody(t *testing.T) {
	access := &fakeMCP{}
	router := newRouter(access, &fakeHooks{}, &fakeAnswers{})

	send(t, router, http.MethodPost, mcpURL, `{"jsonrpc":"2.0","id":7}`, map[string]string{"Authorization": bearer})

	require.Len(t, access.got, 1)
	assert.JSONEq(t, `{"jsonrpc":"2.0","id":7}`, string(access.got[0].Body))
}

func TestPostMCP_ParkedCallEndsWithTheClient(t *testing.T) {
	access := &fakeMCP{park: true, entered: make(chan struct{})}
	router := newRouter(access, &fakeHooks{}, &fakeAnswers{})
	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, mcpURL, strings.NewReader(`{}`))
	req.Header.Set("Authorization", bearer)
	rec := httptest.NewRecorder()
	done := make(chan struct{})

	go func() {
		defer close(done)
		router.ServeHTTP(rec, req)
	}()
	<-access.entered
	cancel()
	<-done

	assert.Empty(t, rec.Body.String())
}

func TestPostMCP_ReadFailureIsABadRequest(t *testing.T) {
	router := newRouter(&fakeMCP{}, &fakeHooks{}, &fakeAnswers{})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, mcpURL, failingReader{})
	req.Header.Set("Authorization", bearer)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

type failingReader struct{}

func (failingReader) Read(
	_ []byte,
) (
	int,
	error,
) {
	return 0, errors.New("broken pipe")
}
