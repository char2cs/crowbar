package phase_test

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/cycle"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/phase"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
)

type quietOutcome struct {
	sample sampler.Sample
	err    error
}

func addingCycle(
	name string,
	ran *atomic.Int64,
	delta int64,
) cycle.Cycle {
	return cycle.Cycle{Name: name, Run: func(
		context.Context,
		harness.Flow,
	) error {
		ran.Add(delta)
		return nil
	}}
}

func gatedStats(
	reads *atomic.Int64,
	arrived chan<- struct{},
	drained <-chan struct{},
	settled int,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		reads.Add(1)
		arrived <- struct{}{}
		<-drained
		_, _ = fmt.Fprintf(w, `{"goroutines":%d}`, settled)
	}
}

func sampleWhenIdle(
	t *testing.T,
	settled int,
) (
	got quietOutcome,
	reads int64,
) {
	t.Helper()
	var count atomic.Int64
	arrived := make(chan struct{}, 1)
	drained := make(chan struct{})
	endpoint := double.ServeEngine(t, `{"data":{"pid":4242}}`, gatedStats(&count, arrived, drained, settled))
	probe := sampler.NewProbe(endpoint, double.FixedRSS(1, nil), &double.SteppedClock{At: time.Unix(0, 0)})
	var quiet phase.Quiet
	done := make(chan quietOutcome, 1)

	go func() {
		sample, err := quiet.Sample(t.Context(), probe)
		done <- quietOutcome{sample: sample, err: err}
	}()
	<-arrived
	close(drained)
	return <-done, count.Load()
}

func TestQuietWrapKeepsTheCyclesAndTheirNames(t *testing.T) {
	var ran atomic.Int64
	var quiet phase.Quiet
	cycles := []cycle.Cycle{addingCycle("one", &ran, 1), addingCycle("two", &ran, 10)}

	wrapped := quiet.Wrap(cycles)

	require.Len(t, wrapped, 2)
	for _, routine := range wrapped {
		require.NoError(t, routine.Run(t.Context(), harness.Flow{}))
	}
	assert.Equal(t, "one", wrapped[0].Name)
	assert.Equal(t, "two", wrapped[1].Name)
	assert.Equal(t, int64(11), ran.Load())
}

func TestQuietSampleReadsOnceAfterTheEngineReportsIdle(t *testing.T) {
	tests := []struct {
		name    string
		settled int
	}{
		{name: "above the baseline", settled: 225},
		{name: "at the baseline", settled: 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, reads := sampleWhenIdle(t, tt.settled)

			require.NoError(t, got.err)
			assert.Equal(t, tt.settled, got.sample.Goroutines)
			assert.Equal(t, int64(1), reads)
		})
	}
}

func TestQuietSampleFailsWhenTheEngineNeverReachesIdle(t *testing.T) {
	endpoint := double.ServeEngine(t, `{"data":{"pid":4242}}`, double.RefuseWith(http.StatusServiceUnavailable, "bus still busy"))
	probe := sampler.NewProbe(endpoint, double.FixedRSS(1, nil), &double.SteppedClock{At: time.Unix(0, 0)})
	var quiet phase.Quiet

	_, err := quiet.Sample(t.Context(), probe)

	require.ErrorIs(t, err, sampler.ErrProbeStatus)
}
