package settle_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettleOnBootSettlesEveryPendingPromptAsADaemonRestart(t *testing.T) {
	w := world.New(t, "claude")
	w.Append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: world.RequestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: world.RunnerOne,
	})

	require.NoError(t, w.Prompt.SettleOnBoot(t.Context()))

	settled := w.Pending(t)
	assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
	assert.Equal(t, ledger.ReasonDaemonRestart, settled.Reason)
	assert.Empty(t, w.State(t).PendingPrompts())
}

func TestSettleOnBootWithNothingPendingChangesNothing(t *testing.T) {
	w := world.New(t, "claude")

	require.NoError(t, w.Prompt.SettleOnBoot(t.Context()))

	assert.Empty(t, w.State(t).PendingPrompts())
}
