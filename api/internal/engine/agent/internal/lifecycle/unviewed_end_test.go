package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type retireRecorder struct {
	retired chan string
}

func (r retireRecorder) Retire(
	_ context.Context,
	runner model.Runner,
	cause string,
) (
	<-chan struct{},
	error,
) {
	r.retired <- runner.ID + "/" + cause
	return nil, nil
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
	return ledger.Stop(st, "", "")
}

type unviewedCase struct {
	name       string
	busy       bool
	viewed     bool
	exiting    bool
	noRunner   bool
	wantRetire bool
}

func (c unviewedCase) run(
	t *testing.T,
) {
	t.Helper()
	ctx := context.Background()
	rows := []ledger.Row(nil)
	if c.busy {
		rows = runningTurnRows(t, "r1")
	}
	store := storeWith(t, rows)
	runners := []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	if c.noRunner {
		runners = nil
	}
	live := liveWith(t, runners)
	if c.exiting {
		live.MarkExiting("r1", "other")
	}
	recorder := retireRecorder{retired: make(chan string, 4)}
	background := thread.NewLiveBackground()
	end := lifecycle.NewUnviewedEnd(store, thread.NewLiveLocks(), live, recorder, background, lifecycle.NewUnviewedSet())
	end.Unviewed(ctx, "t1")
	if c.viewed {
		end.Viewed("t1")
	}
	_, st, err := store.Do(ctx, "t1", settleBusy)
	require.NoError(t, err)
	end.Changed("t1", st)
	if c.wantRetire {
		require.Equal(t, "r1/unviewed", <-recorder.retired)
	}
	background.Stop()
	close(recorder.retired)
	if !c.wantRetire {
		require.Empty(t, recorder.retired)
	}
}

func TestUnviewedEnd(t *testing.T) {
	tests := []unviewedCase{
		{name: "an agent at rest ends once unviewed", wantRetire: true},
		{name: "a busy agent ends when its turn settles", busy: true, wantRetire: true},
		{name: "a viewer returning keeps the agent", busy: true, viewed: true},
		{name: "an agent already ending is left alone", exiting: true},
		{name: "a thread without an agent has nothing to end", noRunner: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
