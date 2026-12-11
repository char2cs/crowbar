package runner_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestFail_MapsAccessErrorsToStatuses(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"wrong token", agent.ErrUnauthorized, http.StatusUnauthorized},
		{"wrapped wrong token", fmt.Errorf("mcp: verify runner: %w", agent.ErrUnauthorized), http.StatusUnauthorized},
		{"unlisted server", problem.ErrNotFound, http.StatusNotFound},
		{"unknown failure", errBoom, http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newRouter(&fakeMCP{err: tc.err}, &fakeHooks{err: tc.err}, &fakeAnswers{})

			posted := send(t, router, http.MethodPost, mcpURL, `{}`, map[string]string{"Authorization": bearer})
			hooked := send(t, router, http.MethodPost, hookURL, `{}`, map[string]string{"X-Crowbar-Runner-Token": "tok"})

			assert.Equal(t, tc.want, posted.Code)
			assert.Equal(t, tc.want, hooked.Code)
		})
	}
}

func TestFail_WritesNothingForAGoneClient(t *testing.T) {
	router := newRouter(&fakeMCP{err: errBoom}, &fakeHooks{}, &fakeAnswers{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, mcpURL, strings.NewReader(`{}`))
	req.Header.Set("Authorization", bearer)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Empty(t, rec.Body.String())
}
