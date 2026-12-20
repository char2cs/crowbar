package settler_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettlerOnBoot_SettlesEveryPendingPromptAsADaemonRestart(t *testing.T) {
	l := newLedger()
	pendingOn(t, l, runnerID)

	require.NoError(t, newSettler(l, "").OnBoot(t.Context()))

	st, err := l.State(t.Context(), threadID)
	require.NoError(t, err)
	settled, ok := st.Receipt(requestID)
	require.True(t, ok)
	assert.Equal(t, prompt.PromptStatusSettled, settled.Status)
	assert.Equal(t, prompt.ReasonDaemonRestart, settled.Reason)
	assert.Empty(t, st.PendingPrompts())
}

func TestSettlerOnBoot_WithNothingPendingChangesNothing(t *testing.T) {
	l := newLedger()

	require.NoError(t, newSettler(l, "").OnBoot(t.Context()))

	st, err := l.State(t.Context(), threadID)
	require.NoError(t, err)
	assert.Empty(t, st.PendingPrompts())
}
