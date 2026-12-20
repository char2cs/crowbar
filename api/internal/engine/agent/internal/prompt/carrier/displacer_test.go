package carrier_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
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

	require.ErrorIs(t, err, submission.ErrBusy)
	assert.Empty(t, w.Spawner.Inputs)
	assert.Equal(t, prompt.PromptStatusSettled, w.Pending(t).Status)
}
