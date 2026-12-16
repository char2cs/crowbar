//go:build testhooks

package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCrashesExtension(
	t *testing.T,
) {
	passthrough := http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusTeapot)
	})
	tests := []struct {
		name    string
		method  string
		target  string
		failure error
		status  int
		want    string
	}{
		{name: "crashes the named extension", method: http.MethodPost, target: "/testhooks/extensions/git/crash", status: http.StatusNoContent, want: "git"},
		{name: "reports a failed crash", method: http.MethodPost, target: "/testhooks/extensions/git/crash", failure: errors.New("boom"), status: http.StatusBadGateway, want: "git"},
		{name: "needs post", method: http.MethodGet, target: "/testhooks/extensions/git/crash", status: http.StatusBadRequest},
		{name: "needs an id", method: http.MethodPost, target: "/testhooks/extensions//crash", status: http.StatusBadRequest},
		{name: "other routes pass through", method: http.MethodGet, target: "/v1/extensions", status: http.StatusTeapot},
		{name: "other testhooks pass through", method: http.MethodPost, target: "/testhooks/extensions/git/enable", status: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			port := &crashPort{}
			var crashed string
			port.bind(func(_ context.Context, id string) error {
				crashed = id
				return tt.failure
			})
			rec := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), tt.method, tt.target, nil)

			crashesExtension(passthrough, port).ServeHTTP(rec, request)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.want, crashed)
		})
	}
}

func TestCrashPortRefusesBeforeTheHostRuns(
	t *testing.T,
) {
	err := (&crashPort{}).crash(t.Context(), "git")

	require.ErrorIs(t, err, errCrashUnbound)
}
