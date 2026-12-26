package limit_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"

	"github.com/stretchr/testify/require"
)

func TestRowsHoldTheBudgetTable(t *testing.T) {
	want := map[string]int64{
		"engine cold start":           int64(400 * time.Millisecond),
		"sidebar snapshot":            int64(30 * time.Millisecond),
		"file change to subtitle":     int64(1500 * time.Millisecond),
		"action to chat shown":        int64(100 * time.Millisecond),
		"request to runner spawned":   int64(300 * time.Millisecond),
		"prompt overhead":             int64(20 * time.Millisecond),
		"fact delivery":               int64(250 * time.Millisecond),
		"idle extensions RSS":         10 * mib,
		"git while active":            64 * mib,
		"cold activation":             int64(150 * time.Millisecond),
		"new-thread footer slot":      int64(150 * time.Millisecond),
		"install-time compile":        int64(5 * time.Second),
		"migration of 10,000 threads": int64(30 * time.Second),
	}
	got := map[string]int64{}
	for _, row := range limit.Rows() {
		got[row.Name] = row.Limit
	}
	require.Equal(t, want, got)
}
