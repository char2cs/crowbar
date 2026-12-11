package runner_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const listChanged = `{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}`

func TestStreamMCP_WritesNoticesUntilTheyEnd(t *testing.T) {
	notices := make(chan []byte, 2)
	notices <- []byte(listChanged)
	notices <- []byte(listChanged)
	close(notices)
	router := newRouter(&fakeMCP{notices: notices}, &fakeHooks{}, &fakeAnswers{})

	rec := send(t, router, http.MethodGet, mcpURL, "", map[string]string{"Authorization": bearer})

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), "text/event-stream")
	want := "event:message\ndata:" + listChanged + "\n\n"
	assert.Equal(t, want+want, rec.Body.String())
}

func TestStreamMCP_RefusedStreamIsAnError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"wrong token", agent.ErrUnauthorized, http.StatusUnauthorized},
		{"server not injected", problem.ErrNotFound, http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newRouter(&fakeMCP{err: tc.err}, &fakeHooks{}, &fakeAnswers{})

			rec := send(t, router, http.MethodGet, mcpURL, "", map[string]string{"Authorization": bearer})

			assert.Equal(t, tc.want, rec.Code)
		})
	}
}

func TestStreamMCP_EndsWhenTheClientLeaves(t *testing.T) {
	notices := make(chan []byte)
	router := newRouter(&fakeMCP{notices: notices}, &fakeHooks{}, &fakeAnswers{})
	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, mcpURL, nil)
	req.Header.Set("Authorization", bearer)
	done := make(chan struct{})

	go func() {
		defer close(done)
		router.ServeHTTP(httptest.NewRecorder(), req)
	}()
	cancel()
	<-done
}
