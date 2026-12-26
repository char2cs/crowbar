package perf_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/perf"
)

func recordMany(
	ring *perf.Ring,
	n int,
) {
	for range n {
		ring.Record("git.diff", time.Microsecond)
	}
}

func enabledRing() *perf.Ring {
	ring := perf.New()
	ring.Enable()
	return ring
}

func TestRecord(t *testing.T) {
	tests := []struct {
		name    string
		ring    func() *perf.Ring
		records int
		want    int
	}{
		{name: "disabled by default records nothing", ring: perf.New, records: 3, want: 0},
		{name: "enabled records each call", ring: enabledRing, records: 3, want: 3},
		{name: "evicts oldest beyond cap", ring: enabledRing, records: perf.Cap + 100, want: perf.Cap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ring := tt.ring()

			recordMany(ring, tt.records)

			assert.Len(t, ring.Snapshot(), tt.want)
		})
	}
}

func TestRecord_CapturesNameAndDuration(t *testing.T) {
	ring := perf.New()
	ring.Enable()

	ring.Record("git.diff", 5*time.Millisecond)

	got := ring.Snapshot()
	require.Len(t, got, 1)
	assert.Equal(t, "git.diff", got[0].Name)
	assert.InDelta(t, 5.0, got[0].DurationMS, 0.001)
}

func TestRecord_ConcurrentIsRaceFree(t *testing.T) {
	ring := perf.New()
	ring.Enable()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { recordMany(ring, 100) })
	}
	wg.Wait()

	assert.Len(t, ring.Snapshot(), perf.Cap)
}

func TestSnapshot_ReturnsCopy(t *testing.T) {
	ring := perf.New()
	ring.Enable()
	ring.Record("a", time.Millisecond)

	got := ring.Snapshot()
	got[0].Name = "mutated"

	assert.Equal(t, "a", ring.Snapshot()[0].Name)
}

func TestReset_ClearsSamplesAndKeepsState(t *testing.T) {
	ring := perf.New()
	ring.Enable()
	ring.Record("a", time.Millisecond)

	ring.Reset()

	assert.Empty(t, ring.Snapshot())
	assert.True(t, ring.Enabled())
}

func TestDisable(t *testing.T) {
	ring := perf.New()
	ring.Enable()

	ring.Disable()

	assert.False(t, ring.Enabled())
}

func TestRings_AreIndependent(t *testing.T) {
	first, second := perf.New(), perf.New()
	first.Enable()

	recordMany(first, 1)
	recordMany(second, 1)

	assert.Len(t, first.Snapshot(), 1)
	assert.Empty(t, second.Snapshot())
	assert.False(t, second.Enabled())
}
