package adapter_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
)

func TestLedger_StampsWritesWithTheInjectedClockAndPurgesByIt(t *testing.T) {
	root := t.TempDir()
	at := time.Unix(1_700_000_000, 0)
	reopenAt := func(now time.Time) *adapter.Container {
		return openAt(t, root, adapter.WithClock(func() time.Time { return now }))
	}
	first := reopenAt(at)
	require.NoError(t, first.Ledger().DeadLetter(t.Context(), ledgerstore.DeadLetter{Reason: "unknown_runner"}))
	require.NoError(t, first.Close())

	tests := []struct {
		name  string
		now   time.Time
		count int
	}{
		{name: "within retention", now: at.Add(time.Hour), count: 1},
		{name: "past retention", now: at.Add(31 * 24 * time.Hour), count: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := reopenAt(tc.now)

			n, err := c.Ledger().DeadLetterCount(t.Context(), "unknown_runner")

			require.NoError(t, err)
			assert.Equal(t, tc.count, n)
			assert.NoError(t, c.Close())
		})
	}
}
