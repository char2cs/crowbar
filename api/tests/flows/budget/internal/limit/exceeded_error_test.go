package limit_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"

	"github.com/stretchr/testify/require"
)

func TestExceededError(t *testing.T) {
	err := limit.Check("slot", millis(10, 200), limit.SlotFooter)
	var exceeded *limit.ExceededError
	require.ErrorAs(t, err, &exceeded)
	require.Equal(t, &limit.ExceededError{Name: "slot", Observed: 200 * time.Millisecond, Limit: limit.SlotFooter}, exceeded)
	require.Equal(t, "budget: slot p95 is 200ms, over the 150ms budget", err.Error())
}
