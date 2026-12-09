package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestSendTypesIntoAnIdleComposer(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)

	got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Equal(t, []string{"\x1b[200~hello\x1b[201~\r"}, w.term.writes)
	assert.Equal(t, runnerOne, got.RunnerID)
	assert.Equal(t, session, got.TerminalSessionID)
	recorded := w.pending(t)
	assert.Equal(t, ledger.DeliveryType, recorded.Delivery)
	assert.Equal(t, runnerOne, recorded.RunnerID)
	assert.Empty(t, w.spawner.inputs)
}
