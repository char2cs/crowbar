package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestSendRestartMarksTheOutgoingRunnerAndQuitsItBeforeSpawning(t *testing.T) {
	w := newWorld(t, "claude")

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Equal(t, []string{threadID}, w.displacer.marked)
	assert.Equal(t, []string{threadID}, w.displacer.quitted)
	_, outgoing := w.live.ByRunner(runnerOne)
	assert.False(t, outgoing)
}

func TestSendRestartIsBusyWhenARunnerRetakesTheThreadWhileTheOutgoingOneQuits(t *testing.T) {
	w := newWorld(t, "claude")
	w.displacer.keep = true

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, prompt.ErrBusy)
	assert.Empty(t, w.spawner.inputs)
	assert.Equal(t, ledger.PromptStatusSettled, w.pending(t).Status)
}
