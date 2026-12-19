package send_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendWhileWorkIsOpenIsBusy(t *testing.T) {
	cases := []struct {
		name string
		seed func(*world.World, *testing.T)
	}{
		{"a running turn", (*world.World).RunningTurn},
		{"a prompt waiting for its receipt", (*world.World).PendingReceipt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Screens.State = terminal.ScreenState{Text: "draft", BracketedPaste: true}
			tc.seed(w, t)

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.ErrorIs(t, err, refusal.ErrBusy)
			assert.Empty(t, w.Spawner.Inputs)
		})
	}
}

func TestSendIsRefusedWhileAMoveIsReady(t *testing.T) {
	w := world.New(t, "claude")
	w.IdleComposer(t)
	w.Append(t, ledger.KindMove, "", ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "f2"})

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, refusal.ErrMoving)
	assert.Empty(t, w.Term.Writes)
	assert.Empty(t, w.Spawner.Inputs)
}

func TestSendReplaysAPriorPromptWithTheSameRequestIDAndSendsNothing(t *testing.T) {
	w := world.New(t, "claude")
	w.IdleComposer(t)
	first, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)
	require.NoError(t, err)

	again, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, w.Term.Writes, 1)
	assert.Empty(t, w.Spawner.Inputs)
}

func TestSendRefusesARequestIDReusedForDifferentTextOrAfterSettling(t *testing.T) {
	cases := []struct {
		name string
		text string
		seed func(*world.World, *testing.T)
	}{
		{"different text", "other", (*world.World).Untouched},
		{"a settled prompt", "hello", (*world.World).SettledPrompt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
				RequestID: world.RequestA, Text: "hello", Origin: ledger.OriginCrowbar,
				Delivery: ledger.DeliveryType, RunnerID: world.RunnerOne,
			})
			tc.seed(w, t)

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, tc.text, world.RequestA)

			require.ErrorIs(t, err, refusal.ErrRequestIDConflict)
		})
	}
}

func TestSendOfAnOrphanedPromptSettlesItAndRefusesItsRequestID(t *testing.T) {
	w := world.New(t, "claude")
	w.Append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: world.RequestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: "carrier",
	})

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, refusal.ErrRequestIDConflict)
	assert.Equal(t, ledger.PromptStatusSettled, w.Pending(t).Status)
}

func TestSendReplayOfALaunchingCarrierNeedsItsLiveRunner(t *testing.T) {
	w := world.New(t, "claude")
	w.Append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: world.RequestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: "carrier",
	})
	end := w.Live.BeginLaunch("carrier")
	defer end()

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, fault.ErrNoLiveRunner)
}

func TestSendWithNoLiveRunnerNeedsALiveTUI(t *testing.T) {
	w := world.New(t, "claude")
	w.Live.Remove(world.RunnerOne)

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, refusal.ErrSessionUnavailable)
}

func TestSendAcceptsTheLargestTextAndNormalisesTheRequestID(t *testing.T) {
	w := world.New(t, "claude")
	w.IdleComposer(t)

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, strings.Repeat("a", 64*1024), strings.ToUpper(world.RequestA))

	require.NoError(t, err)
	assert.Equal(t, world.RequestA, w.Pending(t).RequestID)
}
