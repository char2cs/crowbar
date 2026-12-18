package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
)

func TestSendReplaysAPriorPromptWithTheSameRequestIDAndSendsNothing(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)
	first, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)
	require.NoError(t, err)

	again, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, w.term.writes, 1)
	assert.Empty(t, w.spawner.inputs)
}

func TestSendRefusesARequestIDReusedForDifferentTextOrAfterSettling(t *testing.T) {
	cases := []struct {
		name string
		text string
		seed func(*world, *testing.T)
	}{
		{"different text", "other", (*world).untouched},
		{"a settled prompt", "hello", (*world).settledPrompt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
				RequestID: requestA, Text: "hello", Origin: ledger.OriginCrowbar,
				Delivery: ledger.DeliveryType, RunnerID: runnerOne,
			})
			tc.seed(w, t)

			_, err := w.prompt.Send(t.Context(), threadID, tc.text, requestA)

			require.ErrorIs(t, err, prompt.ErrRequestIDConflict)
		})
	}
}

func TestSendOfAnOrphanedPromptSettlesItAndRefusesItsRequestID(t *testing.T) {
	w := newWorld(t, "claude")
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: "carrier",
	})

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, prompt.ErrRequestIDConflict)
	assert.Equal(t, ledger.PromptStatusSettled, w.pending(t).Status)
}

func TestSendReplayOfALaunchingCarrierNeedsItsLiveRunner(t *testing.T) {
	w := newWorld(t, "claude")
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: "carrier",
	})
	end := w.live.BeginLaunch("carrier")
	defer end()

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, fault.ErrNoLiveRunner)
}
