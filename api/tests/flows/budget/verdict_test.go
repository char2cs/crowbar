package budget_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/budget"
)

func TestCheck(t *testing.T) {
	require.NoError(t, budget.Check("slot", millis(10, 20, 30), 50*time.Millisecond))
	require.NoError(t, budget.Check("slot", millis(150), budget.SlotFooter))
	require.ErrorIs(t, budget.Check("slot", nil, budget.SlotFooter), budget.ErrNoSamples)
	require.EqualError(t, budget.Check("slot", millis(10, 200), budget.SlotFooter), "budget: slot p95 is 200ms, over the 150ms budget")
}
