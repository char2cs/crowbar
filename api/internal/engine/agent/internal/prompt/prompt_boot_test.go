package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestSettleOnBootSettlesEveryPendingPromptAsADaemonRestart(t *testing.T) {
	w := newWorld(t, "claude")
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: runnerOne,
	})

	require.NoError(t, w.prompt.SettleOnBoot(t.Context()))

	settled := w.pending(t)
	assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
	assert.Equal(t, ledger.ReasonDaemonRestart, settled.Reason)
	assert.Empty(t, w.state(t).PendingPrompts())
}

func TestSettleOnBootWithNothingPendingChangesNothing(t *testing.T) {
	w := newWorld(t, "claude")

	require.NoError(t, w.prompt.SettleOnBoot(t.Context()))

	assert.Empty(t, w.state(t).PendingPrompts())
}
