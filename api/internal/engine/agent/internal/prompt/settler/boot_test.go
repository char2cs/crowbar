package settler_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSettleOnBootSettlesEveryPendingPromptAsADaemonRestart(t *testing.T) {
	w := world.New(t, "claude")
	w.Append(t, ledger.KindUserMessage, "U-1", prompt.UserMessage{
		RequestID: world.RequestA, Text: "hello", Origin: prompt.OriginCrowbar,
		Delivery: prompt.DeliveryRestart, RunnerID: world.RunnerOne,
	})

	require.NoError(t, w.Prompt.SettleOnBoot(t.Context()))

	settled := w.Pending(t)
	assert.Equal(t, prompt.PromptStatusSettled, settled.Status)
	assert.Equal(t, prompt.ReasonDaemonRestart, settled.Reason)
	assert.Empty(t, w.State(t).PendingPrompts())
}

func TestSettleOnBootWithNothingPendingChangesNothing(t *testing.T) {
	w := world.New(t, "claude")

	require.NoError(t, w.Prompt.SettleOnBoot(t.Context()))

	assert.Empty(t, w.State(t).PendingPrompts())
}
