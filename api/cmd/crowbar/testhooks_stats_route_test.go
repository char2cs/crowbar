//go:build testhooks

package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal"
)

func TestReadsStats(
	t *testing.T,
) {
	passthrough := http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusTeapot)
	})
	tests := []struct {
		name   string
		method string
		target string
		count  internal.ExpiredLeases
		status int
		body   string
	}{
		{name: "reports", method: http.MethodGet, target: "/testhooks/stats", count: func(context.Context) (int, error) { return 2, nil }, status: http.StatusOK, body: `"expiredLeases":2`},
		{name: "unbound", method: http.MethodGet, target: "/testhooks/stats", status: http.StatusServiceUnavailable, body: errLeasesUnbound.Error()},
		{name: "count fails", method: http.MethodGet, target: "/testhooks/stats", count: func(context.Context) (int, error) { return 0, errors.New("broken") }, status: http.StatusServiceUnavailable, body: "broken"},
		{name: "needs get", method: http.MethodPost, target: "/testhooks/stats", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "other routes pass through", method: http.MethodGet, target: "/v1/spaces", status: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			leases := newHookLeases()
			if tt.count != nil {
				leases.bind(tt.count)
			}
			rec := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), tt.method, tt.target, nil)

			readsStats(passthrough, leases).ServeHTTP(rec, request)

			assert.Equal(t, tt.status, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.body)
		})
	}
}

func TestReadsStats_ReportsGoroutines(
	t *testing.T,
) {
	leases := newHookLeases()
	leases.bind(func(context.Context) (int, error) { return 0, nil })
	rec := httptest.NewRecorder()

	readsStats(http.NotFoundHandler(), leases).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/testhooks/stats", nil))

	assert.Contains(t, rec.Body.String(), `"goroutines":`)
	assert.NotContains(t, rec.Body.String(), `"goroutines":0`)
}
