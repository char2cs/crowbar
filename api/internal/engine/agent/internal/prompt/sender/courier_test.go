package sender_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/sender"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

const threadID = "t1"

type flow struct {
	state      string
	recordErr  error
	exiting    int
	replayed   *submission.Submission
	replayErr  error
	typed      *submission.Submission
	typedErr   error
	relayed    *submission.Submission
	relayErr   error
	quits      int
	idleErr    error
	pendingErr error
	live       bool
	awaited    int
	awaitErr   error
	resolved   int
	launched   []submission.Request[*mapping.AliasDescriptor]
	outgoing   string
	cwd        string
	folderErr  error
}

var errNo = errors.New("no")

func newFlow() *flow {
	return &flow{live: true}
}

func (f *flow) view(
	string,
) (
	view table.View,
	live bool,
) {
	view = table.View{Runner: model.Runner{ID: "r1", ProviderID: "claude"}, Exiting: f.exiting > 0}
	if f.exiting > 0 {
		f.exiting--
	}
	return view, f.live
}

func (f *flow) sender() sender.Sender {
	return sender.New(sender.Deps{
		Holds: lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()),
		Record: func(
			_ context.Context,
			id string,
		) (
			record.Record,
			error,
		) {
			return record.Record{ID: id, State: f.state, Cwd: f.cwd}, f.recordErr
		},
		View:          f.view,
		RequireFolder: func(string) error { return f.folderErr },
		AwaitDormant: func(
			context.Context,
			string,
		) (
			model.Runner,
			bool,
			error,
		) {
			f.awaited++
			f.live = f.live && f.awaitErr != nil
			return model.Runner{}, false, f.awaitErr
		},
		ByThread: func(string) (
			model.Runner,
			bool,
		) {
			return model.Runner{ID: "r1", ProviderID: "claude"}, f.live
		},
		Target: func(
			context.Context,
			string,
			string,
		) (
			submission.Target[*mapping.AliasDescriptor],
			error,
		) {
			return submission.Target[*mapping.AliasDescriptor]{Descriptor: &mapping.AliasDescriptor{ID: "claude"}}, nil
		},
		Replay: func(
			context.Context,
			string,
			string,
			string,
		) (
			submission.Submission,
			bool,
			error,
		) {
			if f.replayed != nil {
				return *f.replayed, true, f.replayErr
			}
			return submission.Submission{}, f.replayErr != nil, f.replayErr
		},
		RequireIdle: func(
			context.Context,
			string,
			string,
		) error {
			return f.idleErr
		},
		RequireNoPending: func(
			context.Context,
			string,
		) error {
			return f.pendingErr
		},
		SendTyped: func(
			context.Context,
			submission.Request[*mapping.AliasDescriptor],
		) (
			submission.Submission,
			bool,
			error,
		) {
			if f.typed != nil {
				return *f.typed, true, f.typedErr
			}
			return submission.Submission{}, f.typedErr != nil, f.typedErr
		},
		SendRelay: func(
			context.Context,
			submission.Request[*mapping.AliasDescriptor],
		) (
			submission.Submission,
			bool,
			error,
		) {
			if f.relayed != nil {
				return *f.relayed, true, nil
			}
			return submission.Submission{}, f.relayErr != nil, f.relayErr
		},
		QuitOutgoing: func(
			context.Context,
			string,
		) error {
			f.quits++
			return nil
		},
		Resolve: func(
			_ context.Context,
			_ string,
			provider string,
			outgoing model.Runner,
			_ *mapping.AliasDescriptor,
		) (
			delivery.Plan[*mapping.AliasDescriptor],
			error,
		) {
			f.resolved++
			return delivery.Plan[*mapping.AliasDescriptor]{Provider: provider, Outgoing: outgoing}, nil
		},
		Launch: func(
			_ context.Context,
			_ lease.Hold,
			sending submission.Request[*mapping.AliasDescriptor],
			planned delivery.Plan[*mapping.AliasDescriptor],
		) (
			submission.Submission,
			error,
		) {
			f.launched = append(f.launched, sending)
			f.outgoing = planned.Outgoing.ID
			return submission.Submission{RunnerID: "r2"}, nil
		},
	})
}

func send(
	t *testing.T,
	f *flow,
	text string,
) (
	submission.Submission,
	error,
) {
	t.Helper()
	return f.sender().Send(t.Context(), threadID, text, requestID)
}

func TestSenderSend_RefusesInvalidInputBeforeTouchingTheThread(t *testing.T) {
	f := newFlow()

	_, err := send(t, f, " ")

	require.Error(t, err)
	assert.Empty(t, f.launched)
}

func TestSenderSend_OnlyAThreadThatHasNotFailedTakesAPrompt(t *testing.T) {
	cases := []struct {
		state    string
		wantErr  error
		launched int
	}{
		{record.StateFailed, record.ErrFailed, 0},
		{record.StateReady, nil, 1},
	}
	for _, tc := range cases {
		t.Run(tc.state, func(t *testing.T) {
			f := newFlow()
			f.state = tc.state

			_, err := send(t, f, "hello")

			require.ErrorIs(t, err, tc.wantErr)
			assert.Len(t, f.launched, tc.launched)
		})
	}
}

func TestSenderSend_OfAnUnknownThreadFails(t *testing.T) {
	f := newFlow()
	f.recordErr = record.ErrNotFound

	_, err := send(t, f, "hello")

	require.ErrorIs(t, err, record.ErrNotFound)
}

func TestSenderSend_ReplaysAPriorPromptWithTheSameRequestIDAndSendsNothing(t *testing.T) {
	f := newFlow()
	f.replayed = &submission.Submission{RunnerID: "r1", TerminalSessionID: "pty-1"}

	got, err := send(t, f, "hello")

	require.NoError(t, err)
	assert.Equal(t, *f.replayed, got)
	assert.Empty(t, f.launched)
	assert.Zero(t, f.resolved)
}

func TestSenderSend_PassesTheRefusalOfAReusedRequestID(t *testing.T) {
	f := newFlow()
	f.replayErr = submission.ErrRequestIDConflict

	_, err := send(t, f, "hello")

	require.ErrorIs(t, err, submission.ErrRequestIDConflict)
}

func TestSenderHeld_LetsTheAdmitHookRefuseOrTakeOver(t *testing.T) {
	cases := []struct {
		name    string
		admit   submission.Admit
		want    submission.Submission
		wantErr error
		launch  int
	}{
		{"it refuses", func(
			record.Record,
			string,
		) (
			submission.Submission,
			bool,
			error,
		) {
			return submission.Submission{}, false, errNo
		}, submission.Submission{}, errNo, 0},
		{"it takes over", func(
			record.Record,
			string,
		) (
			submission.Submission,
			bool,
			error,
		) {
			return submission.Submission{RunnerID: "hook"}, true, nil
		}, submission.Submission{RunnerID: "hook"}, nil, 0},
		{"it lets the send go on", func(
			record.Record,
			string,
		) (
			submission.Submission,
			bool,
			error,
		) {
			return submission.Submission{}, false, nil
		}, submission.Submission{RunnerID: "r2"}, nil, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFlow()
			held, _, err := lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()).Acquire(t.Context(), threadID)
			require.NoError(t, err)
			defer held.Release()

			got, err := f.sender().Held(t.Context(), held, threadID, "hello", requestID, tc.admit)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
			assert.Len(t, f.launched, tc.launch)
		})
	}
}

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

func TestRegression_SenderSend_ASessionLostOnALiveRunnerGoesToAFreshOne(t *testing.T) {
	f := newFlow()
	f.relayErr = submission.ErrSessionLost

	got, err := send(t, f, "hi")

	require.NoError(t, err)
	assert.Equal(t, "r2", got.RunnerID)
	assert.Equal(t, 1, f.quits)
	require.Len(t, f.launched, 1)
	assert.Empty(t, f.outgoing)
}

func TestSenderSend_PassesARelayFailure(t *testing.T) {
	f := newFlow()
	f.relayErr = errNo

	_, err := send(t, f, "hi")

	require.ErrorIs(t, err, errNo)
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

func TestSenderSend_WaitsForAnExitingRunnerToLeaveThenSeesNoLiveTUI(t *testing.T) {
	f := newFlow()
	f.exiting = 1

	_, err := send(t, f, "hello")

	require.ErrorIs(t, err, submission.ErrSessionUnavailable)
	assert.Equal(t, 1, f.awaited)
	assert.Empty(t, f.launched)
}

func TestSenderSend_GivesUpOnAnExitingRunnerWhenItsContextEnds(t *testing.T) {
	f := newFlow()
	f.exiting = 1
	f.awaitErr = context.Canceled

	_, err := send(t, f, "hello")

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, f.launched)
}

func TestSend_RefusesAThreadWhoseFolderIsGoneBeforeAnythingIsRecorded(t *testing.T) {
	gone := errors.New("This thread’s folder no longer exists")
	f := newFlow()
	f.cwd, f.folderErr = "/gone", gone

	_, err := send(t, f, "hello")

	require.ErrorIs(t, err, gone)
	f.folderErr = nil
	_, err = send(t, f, "hello")
	require.NoError(t, err)
}
