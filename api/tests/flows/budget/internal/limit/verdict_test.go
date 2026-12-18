package limit_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"

	"github.com/stretchr/testify/require"
)

func TestCheck(t *testing.T) {
	require.NoError(t, limit.Check("slot", millis(10, 20, 30), 50*time.Millisecond))
	require.NoError(t, limit.Check("slot", millis(150), limit.SlotFooter))
	require.ErrorIs(t, limit.Check("slot", nil, limit.SlotFooter), limit.ErrNoSamples)
	require.EqualError(t, limit.Check("slot", millis(10, 200), limit.SlotFooter), "budget: slot p95 is 200ms, over the 150ms budget")
}
