package run

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
)

func TestEnd_Record(t *testing.T) {
	at := time.Date(2026, time.October, 17, 1, 2, 3, 0, time.UTC)
	end := End{Run: "r-1", Outcome: ledger.OutcomeInterrupted, Detail: "stopped"}

	got := end.Record(at, 3, count.Counts{"rows": 4})

	assert.Equal(t, ledger.KindRunEnd, got.Kind)
	assert.Equal(t, at, got.At)
	assert.Equal(t, "r-1", got.Run)
	assert.Equal(t, ledger.OutcomeInterrupted, got.Outcome)
	assert.Equal(t, "stopped", got.Error)
	assert.Equal(t, count.Counts{"rows": 4}, got.Counts)
	require.NotNil(t, got.To)
	assert.Equal(t, 3, *got.To)
}
