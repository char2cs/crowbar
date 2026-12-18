package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
)

func TestSendOfAnUnknownThreadFails(t *testing.T) {
	w := newWorld(t, "claude")

	_, err := w.prompt.Send(t.Context(), "gone", "hello", requestA)

	require.ErrorIs(t, err, fault.ErrDeleted)
}

func TestSendWithAnUnresolvableProviderFails(t *testing.T) {
	w := newWorld(t, "claude")
	boom := assert.AnError
	w.agents.err = boom

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, boom)
}

func TestSendWithNoLiveRunnerNeedsALiveTUI(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, prompt.ErrSessionUnavailable)
}
