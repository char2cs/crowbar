package sender_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSenderSend_WithNoLiveRunnerNeedsALiveTUI(t *testing.T) {
	f := newFlow()
	f.live = false

	_, err := send(t, f, "hello")

	require.ErrorIs(t, err, submission.ErrSessionUnavailable)
	assert.Empty(t, f.launched)
}

func TestSenderSend_TypesIntoTheComposerWhenTheTypedSenderTakesIt(t *testing.T) {
	f := newFlow()
	f.typed = &submission.Submission{RunnerID: "r1", TerminalSessionID: "pty-1"}

	got, err := send(t, f, "hello")

	require.NoError(t, err)
	assert.Equal(t, *f.typed, got)
	assert.Empty(t, f.launched)
}

func TestSenderSend_PassesATypedFailure(t *testing.T) {
	f := newFlow()
	f.typedErr = submission.ErrOutcomeUnknown

	_, err := send(t, f, "hello")

	require.ErrorIs(t, err, submission.ErrOutcomeUnknown)
	assert.Empty(t, f.launched)
}

func TestSenderSend_WhileWorkIsOpenIsBusy(t *testing.T) {
	cases := []struct {
		name string
		prep func(*flow)
	}{
		{"a running turn", func(f *flow) { f.idleErr = submission.ErrBusy }},
		{"a prompt waiting for its receipt", func(f *flow) { f.pendingErr = submission.ErrBusy }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFlow()
			tc.prep(f)

			_, err := send(t, f, "hello")

			require.ErrorIs(t, err, submission.ErrBusy)
			assert.Empty(t, f.launched)
		})
	}
}

func TestSenderSend_PushesOverTheRelayWhenItTakesTheRequest(t *testing.T) {
	f := newFlow()
	f.relayed = &submission.Submission{RunnerID: "r1"}

	got, err := send(t, f, "hello")

	require.NoError(t, err)
	assert.Equal(t, "r1", got.RunnerID)
	assert.Empty(t, f.launched)
}

func TestSenderSend_FallsBackToTheCarrierLaunchWithTheLiveRunner(t *testing.T) {
	f := newFlow()

	got, err := send(t, f, "hello")

	require.NoError(t, err)
	assert.Equal(t, "r2", got.RunnerID)
	require.Len(t, f.launched, 1)
	assert.Equal(t, "hello", f.launched[0].Text)
	assert.Equal(t, "r1", f.launched[0].Live.ID)
	assert.Equal(t, 1, f.resolved)
}
