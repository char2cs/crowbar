//go:build testhooks

package signal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/idle"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func settled(
	t *testing.T,
	gauge *idle.Gauge,
) bool {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return gauge.Wait(ctx) == nil
}

func TestIdleSettlesAfterCoalescedSignals(
	t *testing.T,
) {
	gauge := idle.NewGauge()
	q := signal.NewQueue(gauge)
	sig := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a"}
	for range 200 {
		q.Push(sig)
		q.Push(sig)
	}

	_, err := q.Next(t.Context())
	require.NoError(t, err)
	require.False(t, settled(t, gauge))
	gauge.End(1)

	require.True(t, settled(t, gauge))
}

func TestCloseSettlesQueuedSignalsAndDiscardsLaterOnes(
	t *testing.T,
) {
	gauge := idle.NewGauge()
	q := signal.NewQueue(gauge)
	q.Push(signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a"})
	q.Push(signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/b"})
	require.False(t, settled(t, gauge))

	q.Close()
	q.Push(signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/c"})

	require.True(t, settled(t, gauge))
	q.Close()
	require.True(t, settled(t, gauge))
}
