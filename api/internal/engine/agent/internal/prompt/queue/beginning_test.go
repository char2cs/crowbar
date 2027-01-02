package queue_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
)

func TestBegin_SendsTheFirstMessageUnderItsOwnID(t *testing.T) {
	w := newWorld(t, "first", "second")

	require.NoError(t, w.queue.Begin(t.Context(), threadID, "first", "text of first"))

	require.Len(t, w.delivered, 1)
	assert.Equal(t, "first", w.delivered[0].RequestID)
	assert.Equal(t, []string{"second"}, w.waiting())
}

func TestBegin_LeavesOutAFirstMessageThatWasTakenBack(t *testing.T) {
	w := newWorld(t, "first")
	taken, err := ledgerqueue.Withdraw("first", "tb")
	require.NoError(t, err)
	w.apply(taken)

	require.NoError(t, w.queue.Begin(t.Context(), threadID, "first", "text of first"))

	assert.Empty(t, w.delivered)
}

func TestBegin_AfterAFailureSendsAgainUnderANewID(t *testing.T) {
	w := newWorld(t, "first")
	w.reason = ledgerprompt.ReasonDeliveryFailed
	require.NoError(t, w.queue.Begin(t.Context(), threadID, "first", "text of first"))
	w.reason = ""

	require.NoError(t, w.queue.Begin(t.Context(), threadID, "first", "text of first"))

	require.Len(t, w.delivered, 2)
	require.NoError(t, uuid.Validate(w.delivered[1].RequestID))
	assert.Equal(t, "first", w.delivered[1].RetryOf)
}
