package carry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendRestartMarksTheOutgoingRunnerAndQuitsItBeforeSpawning(t *testing.T) {
	w := world.New(t, "claude")

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.Equal(t, []string{world.ThreadID}, w.Displacer.Marked)
	assert.Equal(t, []string{world.ThreadID}, w.Displacer.Quitted)
	_, outgoing := w.Live.ByRunner(world.RunnerOne)
	assert.False(t, outgoing)
}

func TestSendRestartIsBusyWhenARunnerRetakesTheThreadWhileTheOutgoingOneQuits(t *testing.T) {
	w := world.New(t, "claude")
	w.Displacer.Keep = true

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, refusal.ErrBusy)
	assert.Empty(t, w.Spawner.Inputs)
	assert.Equal(t, ledger.PromptStatusSettled, w.Pending(t).Status)
}
