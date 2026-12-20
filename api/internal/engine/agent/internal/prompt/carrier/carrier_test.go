package carrier_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSendRestartsTheProviderWithTheCarrier(t *testing.T) {
	w := world.New(t, "claude")
	w.Screens.State = terminal.ScreenState{Text: "draft", BracketedPaste: true}

	got, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	require.Len(t, w.Spawner.Inputs, 1)
	in := w.Spawner.Inputs[0]
	assert.Equal(t, got.RunnerID, in.RunnerID)
	assert.Equal(t, "pty-2", got.TerminalSessionID)
	assert.Equal(t, "hello", in.PromptMessage)
	assert.Equal(t, "earlier talk", in.Conversation)
	assert.NotEmpty(t, in.FinalSteps)
	assert.Equal(t, []string{world.ThreadID}, w.Displacer.Marked)
	assert.Equal(t, []string{world.ThreadID}, w.Displacer.Quitted)
	recorded := w.Pending(t)
	assert.Equal(t, prompt.DeliveryRestart, recorded.Delivery)
	assert.Equal(t, got.RunnerID, recorded.RunnerID)
}

func TestSendRestartWithAReplacementThatHasNoDeliveryIdentityIsUncertain(t *testing.T) {
	w := world.New(t, "claude")
	w.Spawner.Session = ""

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, submission.ErrOutcomeUnknown)
	assert.Equal(t, prompt.PromptStatusSettled, w.Pending(t).Status)
}

func TestSendRestartWithAReplacementOverAPIIsDelivered(t *testing.T) {
	w := world.New(t, "claude")
	w.Spawner.Session = ""
	w.Spawner.ViaAPI = true

	got, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.NotEmpty(t, got.RunnerID)
	assert.Empty(t, got.TerminalSessionID)
}
