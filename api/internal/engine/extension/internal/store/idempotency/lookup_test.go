package idempotency_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
)

func TestEntriesExpireAfterRetentionAndSurviveRestart(t *testing.T) {
	key := idempotency.WriteKey{Call: "k", Import: "events.emit"}
	tests := []struct {
		name    string
		elapsed time.Duration
		kept    bool
	}{
		{name: "just before expiry", elapsed: idempotency.Retention - time.Nanosecond, kept: true},
		{name: "at expiry", elapsed: idempotency.Retention},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			records := newMemoryRecords()
			clock := newFakeClock()
			require.NoError(t, idempotency.New(records, clock).Remember(ctx, key, []byte("a"), []byte("r")))
			clock.advance(tt.elapsed)

			_, _, err := idempotency.New(records, clock).Replay(ctx, key, []byte("different"))

			require.Equal(t, tt.kept, err != nil)
			require.Equal(t, tt.kept, records.size() == 1)
		})
	}
}
