//go:build testhooks

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAdvancesClock(
	t *testing.T,
) {
	passthrough := http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusTeapot)
	})
	tests := []struct {
		name     string
		method   string
		target   string
		body     string
		status   int
		advanced bool
	}{
		{name: "advances", method: http.MethodPost, target: "/testhooks/clock", body: `{"millis":1500}`, status: http.StatusNoContent, advanced: true},
		{name: "refuses zero", method: http.MethodPost, target: "/testhooks/clock", body: `{"millis":0}`, status: http.StatusBadRequest},
		{name: "refuses garbage", method: http.MethodPost, target: "/testhooks/clock", body: `nope`, status: http.StatusBadRequest},
		{name: "needs post", method: http.MethodGet, target: "/testhooks/clock", body: `{"millis":10}`, status: http.StatusBadRequest},
		{name: "other routes pass through", method: http.MethodGet, target: "/v1/spaces", status: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := newManualClock()
			before := clock.Now()
			rec := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), tt.method, tt.target, strings.NewReader(tt.body))

			advancesClock(passthrough, clock).ServeHTTP(rec, request)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.advanced, clock.Now().Sub(before) >= time.Second)
		})
	}
}
