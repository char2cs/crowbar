//go:build testhooks

package probe

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/option"
)

func leases(
	n int,
	err error,
) option.ExpiredLeases {
	return func(context.Context) (
		int,
		error,
	) {
		return n, err
	}
}

func busy(
	err error,
) option.BusIdle {
	return func(context.Context) error {
		return err
	}
}

func boundStats(
	count option.ExpiredLeases,
	idle option.BusIdle,
	rest option.BusIdle,
) Reader {
	stats := New()
	if count != nil {
		stats.Bind(count)
	}
	if idle != nil || rest != nil {
		stats.BindIdle(idle, rest)
	}
	return stats
}

func serveStats(
	t *testing.T,
	next http.Handler,
	stats Reader,
	method string,
	target string,
) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	Route(next, stats).ServeHTTP(rec, request)
	return rec
}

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
		count  option.ExpiredLeases
		idle   option.BusIdle
		status int
		body   string
	}{
		{name: "reports", method: http.MethodGet, target: "/testhooks/stats", count: leases(2, nil), idle: busy(nil), status: http.StatusOK, body: `"expiredLeases":2`},
		{name: "unbound", method: http.MethodGet, target: "/testhooks/stats", status: http.StatusServiceUnavailable, body: errStatsUnbound.Error()},
		{name: "count fails", method: http.MethodGet, target: "/testhooks/stats", count: leases(0, errors.New("broken")), idle: busy(nil), status: http.StatusServiceUnavailable, body: "broken"},
		{name: "bus never idles", method: http.MethodGet, target: "/testhooks/stats", count: leases(2, nil), idle: busy(errors.New("still busy")), status: http.StatusServiceUnavailable, body: "still busy"},
		{name: "needs get", method: http.MethodPost, target: "/testhooks/stats", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "other routes pass through", method: http.MethodGet, target: "/v1/spaces", status: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveStats(t, passthrough, boundStats(tt.count, tt.idle, nil), tt.method, tt.target)

			assert.Equal(t, tt.status, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.body)
		})
	}
}

func TestReadsStats_ReportsGoroutines(
	t *testing.T,
) {
	rec := serveStats(t, http.NotFoundHandler(), boundStats(leases(0, nil), busy(nil), nil), http.MethodGet, "/testhooks/stats")

	assert.Contains(t, rec.Body.String(), `"goroutines":`)
	assert.NotContains(t, rec.Body.String(), `"goroutines":0`)
}

func TestReadsStats_WaitsForTheBusBeforeReadingGoroutines(
	t *testing.T,
) {
	var order []string
	count := option.ExpiredLeases(func(context.Context) (
		int,
		error,
	) {
		order = append(order, "expired")
		return 0, nil
	})
	idle := option.BusIdle(func(context.Context) error {
		order = append(order, "idle")
		return nil
	})

	serveStats(t, http.NotFoundHandler(), boundStats(count, idle, nil), http.MethodGet, "/testhooks/stats")

	assert.Equal(t, []string{"idle", "expired"}, order)
}
