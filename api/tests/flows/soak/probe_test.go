package soak_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

type steppedClock struct {
	at time.Time
}

func (c *steppedClock) Now() time.Time {
	c.at = c.at.Add(time.Minute)
	return c.at
}

func (*steppedClock) Ticker(
	time.Duration,
) (
	ticks <-chan time.Time,
	stop func(),
) {
	return nil, func() {}
}

func writeBody(
	body string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = w.Write([]byte(body))
	}
}

func refuseWith(
	status int,
	message string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		http.Error(w, message, status)
	}
}

func serveEngine(
	t *testing.T,
	health string,
	stats http.HandlerFunc,
) client.Endpoint {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/health", writeBody(health))
	mux.HandleFunc("/testhooks/stats", stats)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	endpoint, err := client.NewEndpoint(server.URL)
	require.NoError(t, err)
	return endpoint
}

func engineStub(
	t *testing.T,
	stats int,
) client.Endpoint {
	t.Helper()
	handler := writeBody(`{"goroutines":120,"expiredLeases":1}`)
	if stats != http.StatusOK {
		handler = refuseWith(stats, "down")
	}
	return serveEngine(t, `{"data":{"status":"ok","pid":4242,"chatDeadLetters":3}}`, handler)
}

func fixedRSS(
	kib int64,
	err error,
) soak.RSSReader {
	return func(
		_ context.Context,
		_ int,
	) (
		int64,
		error,
	) {
		return kib, err
	}
}

func TestProbeSample(t *testing.T) {
	var readPID int
	rss := soak.RSSReader(func(
		_ context.Context,
		pid int,
	) (
		int64,
		error,
	) {
		readPID = pid
		return 65536, nil
	})
	probe := soak.NewProbe(engineStub(t, http.StatusOK), rss, &steppedClock{at: time.Unix(0, 0)})

	sample, err := probe.Sample(t.Context())

	require.NoError(t, err)
	assert.Equal(t, soak.Sample{At: time.Minute, PID: 4242, RSSKiB: 65536, Goroutines: 120, ExpiredLeases: 1, DeadLetters: 3}, sample)
	assert.Equal(t, 4242, readPID)
}

func TestProbeSampleFailures(t *testing.T) {
	tests := []struct {
		name  string
		stats int
		rss   soak.RSSReader
		want  error
	}{
		{name: "stats route refuses", stats: http.StatusServiceUnavailable, rss: fixedRSS(1, nil), want: soak.ErrProbeStatus},
		{name: "rss unreadable", stats: http.StatusOK, rss: fixedRSS(0, context.Canceled), want: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			probe := soak.NewProbe(engineStub(t, tt.stats), tt.rss, &steppedClock{})

			_, err := probe.Sample(t.Context())

			require.ErrorIs(t, err, tt.want)
		})
	}
}
