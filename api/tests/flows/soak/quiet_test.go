package soak_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

func TestQuietWrapKeepsTheCyclesAndTheirNames(t *testing.T) {
	var ran atomic.Int64
	var quiet soak.Quiet
	cycles := []soak.Cycle{
		{Name: "one", Run: func(context.Context, soak.Flow) error { ran.Add(1); return nil }},
		{Name: "two", Run: func(context.Context, soak.Flow) error { ran.Add(10); return nil }},
	}

	wrapped := quiet.Wrap(cycles)

	require.Len(t, wrapped, 2)
	for _, cycle := range wrapped {
		require.NoError(t, cycle.Run(t.Context(), soak.Flow{}))
	}
	assert.Equal(t, "one", wrapped[0].Name)
	assert.Equal(t, "two", wrapped[1].Name)
	assert.Equal(t, int64(11), ran.Load())
}

func goroutineEngine(
	t *testing.T,
	counts []int,
) client.Endpoint {
	t.Helper()
	var reads atomic.Int64
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"pid":4242}}`))
	})
	mux.HandleFunc("/testhooks/stats", func(w http.ResponseWriter, _ *http.Request) {
		index := min(int(reads.Add(1))-1, len(counts)-1)
		_, _ = fmt.Fprintf(w, `{"goroutines":%d}`, counts[index])
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	endpoint, err := client.NewEndpoint(server.URL)
	require.NoError(t, err)
	return endpoint
}

func TestQuietSampleWaitsForInFlightEngineWorkToDrain(t *testing.T) {
	tests := []struct {
		name   string
		counts []int
		want   int
	}{
		{name: "already settled", counts: []int{225, 225}, want: 225},
		{name: "work draining", counts: []int{301, 250, 226, 225, 226}, want: 225},
		{name: "a rise after the floor is ignored", counts: []int{225, 240}, want: 225},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rss := func(context.Context, int) (int64, error) { return 1, nil }
			probe := soak.NewProbe(goroutineEngine(t, tt.counts), rss, &steppedClock{at: time.Unix(0, 0)})
			var quiet soak.Quiet

			sample, err := quiet.Sample(t.Context(), probe)

			require.NoError(t, err)
			assert.Equal(t, tt.want, sample.Goroutines)
		})
	}
}
