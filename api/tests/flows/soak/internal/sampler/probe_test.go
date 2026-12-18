package sampler_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
)

func TestProbeSample(t *testing.T) {
	var readPID int
	rss := sampler.RSSReader(func(
		_ context.Context,
		pid int,
	) (
		int64,
		error,
	) {
		readPID = pid
		return 65536, nil
	})
	probe := sampler.NewProbe(double.EngineStub(t, http.StatusOK), rss, &double.SteppedClock{At: time.Unix(0, 0)})

	sample, err := probe.Sample(t.Context())

	require.NoError(t, err)
	assert.Equal(t, sampler.Sample{At: time.Minute, PID: 4242, RSSKiB: 65536, Goroutines: 120, ExpiredLeases: 1, DeadLetters: 3}, sample)
	assert.Equal(t, 4242, readPID)
}

func TestProbeSampleFailures(t *testing.T) {
	tests := []struct {
		name  string
		stats int
		rss   sampler.RSSReader
		want  error
	}{
		{name: "stats route refuses", stats: http.StatusServiceUnavailable, rss: double.FixedRSS(1, nil), want: sampler.ErrProbeStatus},
		{name: "rss unreadable", stats: http.StatusOK, rss: double.FixedRSS(0, context.Canceled), want: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			probe := sampler.NewProbe(double.EngineStub(t, tt.stats), tt.rss, &double.SteppedClock{})

			_, err := probe.Sample(t.Context())

			require.ErrorIs(t, err, tt.want)
		})
	}
}
