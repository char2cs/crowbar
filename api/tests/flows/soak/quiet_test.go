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

func TestQuietSampleReadsOnceAfterTheEngineReportsIdle(t *testing.T) {
	tests := []struct {
		name    string
		busy    int
		settled int
	}{
		{name: "plateau while work is in flight", busy: 298, settled: 225},
		{name: "already settled", busy: 225, settled: 225},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reads atomic.Int64
			arrived := make(chan struct{}, 1)
			drained := make(chan struct{})
			mux := http.NewServeMux()
			mux.HandleFunc("/v1/health", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"data":{"pid":4242}}`))
			})
			mux.HandleFunc("/testhooks/stats", func(w http.ResponseWriter, r *http.Request) {
				reads.Add(1)
				arrived <- struct{}{}
				select {
				case <-drained:
					_, _ = fmt.Fprintf(w, `{"goroutines":%d}`, tt.settled)
				case <-r.Context().Done():
					_, _ = fmt.Fprintf(w, `{"goroutines":%d}`, tt.busy)
				}
			})
			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)
			endpoint, err := client.NewEndpoint(server.URL)
			require.NoError(t, err)
			rss := func(context.Context, int) (int64, error) { return 1, nil }
			probe := soak.NewProbe(endpoint, rss, &steppedClock{at: time.Unix(0, 0)})
			var quiet soak.Quiet
			type outcome struct {
				sample soak.Sample
				err    error
			}
			done := make(chan outcome, 1)

			go func() {
				sample, sampleErr := quiet.Sample(t.Context(), probe)
				done <- outcome{sample: sample, err: sampleErr}
			}()
			<-arrived
			close(drained)
			got := <-done

			require.NoError(t, got.err)
			assert.Equal(t, tt.settled, got.sample.Goroutines)
			assert.Equal(t, int64(1), reads.Load())
		})
	}
}

func TestQuietSampleFailsWhenTheEngineNeverReachesIdle(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"pid":4242}}`))
	})
	mux.HandleFunc("/testhooks/stats", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "bus still busy", http.StatusServiceUnavailable)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	endpoint, err := client.NewEndpoint(server.URL)
	require.NoError(t, err)
	rss := func(context.Context, int) (int64, error) { return 1, nil }
	probe := soak.NewProbe(endpoint, rss, &steppedClock{at: time.Unix(0, 0)})
	var quiet soak.Quiet

	_, err = quiet.Sample(t.Context(), probe)

	require.ErrorIs(t, err, soak.ErrProbeStatus)
}
