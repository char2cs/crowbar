package settle_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"
)

func TestHaltedSettle_EndsWhatNoRunnerIsLeftToEnd(t *testing.T) {
	store := settle.StoreWith(t, settle.RunningTurnRows(t, "r1"))

	err := settle.NewHalted(store, "extension_off").Settle(t.Context(), "t1")

	require.NoError(t, err)
	st, err := store.State(t.Context(), "t1")
	require.NoError(t, err)
	last, ok := st.LastTurn()
	require.True(t, ok)
	assert.Equal(t, "extension_off", last.Reason)
}
