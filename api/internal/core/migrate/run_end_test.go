package migrate

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunEnd_Record(t *testing.T) {
	at := time.Date(2026, time.October, 17, 1, 2, 3, 0, time.UTC)
	end := runEnd{run: "r-1", outcome: outcomeInterrupted, detail: "stopped"}

	got := end.record(at, 3, Counts{"rows": 4})

	assert.Equal(t, kindRunEnd, got.Kind)
	assert.Equal(t, at, got.At)
	assert.Equal(t, "r-1", got.Run)
	assert.Equal(t, outcomeInterrupted, got.Outcome)
	assert.Equal(t, "stopped", got.Error)
	assert.Equal(t, Counts{"rows": 4}, got.Counts)
	require.NotNil(t, got.To)
	assert.Equal(t, 3, *got.To)
}
