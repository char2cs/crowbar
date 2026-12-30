package unviewed_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
)

type retireRecorder struct {
	Live    table.Table[runnerexit.Exit]
	Retired chan string
	Marked  chan string
	exiting chan bool
}

func (r retireRecorder) MarkEnding(
	runner model.Runner,
	cause string,
) (
	<-chan struct{},
	bool,
) {
	r.Marked <- runner.ID + "/" + cause
	return r.Live.MarkExiting(runner.ID, cause)
}

func (r retireRecorder) EndMarked(
	_ context.Context,
	runner model.Runner,
) error {
	view, _ := r.Live.View(runner.CurrentChatID)
	r.exiting <- view.Exiting
	r.Retired <- runner.ID
	return nil
}

func settleBusy(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	if !st.Busy() {
		return nil, nil
	}
	return modelrunner.Stop(st, "", "", turn.ReasonStopped)
}

type unviewedCase struct {
	name       string
	busy       bool
	viewed     bool
	exiting    bool
	noRunner   bool
	owedErr    error
	unattended bool
	neverShown bool
	wantRetire bool
}

func (c unviewedCase) left(
	context.Context,
	string,
) bool {
	return c.unattended
}

func (c unviewedCase) finished(
	context.Context,
	string,
) error {
	return c.owedErr
}

func (c unviewedCase) run(
	t *testing.T,
) {
	t.Helper()
	ctx := context.Background()
	rows := []ledger.Row(nil)
	if c.busy {
		rows = unviewed.RunningTurnRows(t, "r1")
	}
	store := unviewed.StoreWith(t, rows)
	runners := []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	if c.noRunner {
		runners = nil
	}
	live := unviewed.LiveWith(t, runners)
	if c.exiting {
		live.MarkExiting("r1", "other")
	}
	recorder := retireRecorder{
		Live: live, Retired: make(chan string, 4), Marked: make(chan string, 4), exiting: make(chan bool, 4),
	}
	background := presence.NewBackground()
	end := unviewed.NewUnviewing(store, exclusion.NewLocks(), live, recorder, background, unviewed.NewViewedState(), c.finished, c.left)
	if !c.neverShown {
		end.Unviewed(ctx, "t1")
	}
	if c.viewed {
		end.Viewed("t1")
	}
	_, st, err := store.Do(ctx, "t1", settleBusy)
	require.NoError(t, err)
	end.Changed("t1", st)
	if c.wantRetire {
		require.Equal(t, "r1/unviewed", <-recorder.Marked)
		require.True(t, <-recorder.exiting)
		require.Equal(t, "r1", <-recorder.Retired)
	}
	background.Stop()
	close(recorder.Retired)
	if !c.wantRetire {
		require.Empty(t, recorder.Retired)
	}
}

func TestUnviewedEnd(t *testing.T) {
	tests := []unviewedCase{
		{name: "an agent at rest ends once unviewed", wantRetire: true},
		{name: "a busy agent ends when its turn settles", busy: true, wantRetire: true},
		{name: "a viewer returning keeps the agent", busy: true, viewed: true},
		{name: "an agent already ending is left alone", exiting: true},
		{name: "a thread without an agent has nothing to end", noRunner: true},
		{name: "an agent whose work cannot be awaited is left alone", owedErr: errors.New("shutting down")},
		{name: "a chat nobody opened and no extension started is left alone", neverShown: true},
		{name: "an extension's chat nobody ever opened ends when it gets quiet", neverShown: true, unattended: true, wantRetire: true},
		{name: "an extension's chat ends after the turn nobody watched", neverShown: true, unattended: true, busy: true, wantRetire: true},
		{name: "an extension's chat that an app shows is kept", viewed: true, unattended: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
