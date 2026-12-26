//go:build testhooks

package probe

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/option"
)

func TestRestRoute(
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
		rest   option.BusIdle
		status int
	}{
		{name: "answers once the bus is at rest", method: http.MethodGet, target: "/testhooks/rest", rest: busy(nil), status: http.StatusNoContent},
		{name: "unbound", method: http.MethodGet, target: "/testhooks/rest", status: http.StatusServiceUnavailable},
		{name: "bus never rests", method: http.MethodGet, target: "/testhooks/rest", rest: busy(errors.New("still busy")), status: http.StatusServiceUnavailable},
		{name: "needs get", method: http.MethodPost, target: "/testhooks/rest", rest: busy(nil), status: http.StatusBadRequest},
		{name: "other routes pass through", method: http.MethodGet, target: "/v1/spaces", rest: busy(nil), status: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			RestRoute(passthrough, boundStats(nil, nil, tt.rest)).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.target, nil))

			assert.Equal(t, tt.status, rec.Code)
		})
	}
}
