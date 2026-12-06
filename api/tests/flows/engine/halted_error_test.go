package engine_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestHaltedError(t *testing.T) {
	err := error(&engine.HaltedError{Message: "ledger newer"})
	require.ErrorIs(t, err, engine.ErrHalted)
	require.EqualError(t, err, "engine: daemon halted: ledger newer")
	var halted *engine.HaltedError
	require.ErrorAs(t, err, &halted)
	require.Equal(t, "ledger newer", halted.Message)
}
