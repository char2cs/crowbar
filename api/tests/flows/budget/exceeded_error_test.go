package budget_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/budget"
)

func TestExceededError(t *testing.T) {
	err := budget.Check("slot", millis(10, 200), budget.SlotFooter)
	var exceeded *budget.ExceededError
	require.ErrorAs(t, err, &exceeded)
	require.Equal(t, &budget.ExceededError{Name: "slot", Observed: 200 * time.Millisecond, Limit: budget.SlotFooter}, exceeded)
	require.Equal(t, "budget: slot p95 is 200ms, over the 150ms budget", err.Error())
}
