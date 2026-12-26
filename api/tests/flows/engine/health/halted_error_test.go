package health_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/health"

	"github.com/stretchr/testify/require"
)

func TestHaltedError(t *testing.T) {
	err := error(&health.HaltedError{Message: "ledger newer"})
	require.ErrorIs(t, err, health.ErrHalted)
	require.EqualError(t, err, "engine: daemon halted: ledger newer")
	var halted *health.HaltedError
	require.ErrorAs(t, err, &halted)
	require.Equal(t, "ledger newer", halted.Message)
}
