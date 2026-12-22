package limit_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"

	"github.com/stretchr/testify/require"
)

func TestExceededError(t *testing.T) {
	err := limit.Timed(limit.SlotFooter(), millis(10, 200), nil).Err()
	var exceeded *limit.ExceededError
	require.ErrorAs(t, err, &exceeded)
	require.Equal(t, &limit.ExceededError{Row: limit.SlotFooter(), Observed: int64(200 * time.Millisecond)}, exceeded)
	require.Equal(t, "budget: new-thread footer slot p95 is 200ms, over the 150ms budget", err.Error())
}
