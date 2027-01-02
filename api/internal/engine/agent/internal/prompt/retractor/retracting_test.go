package retractor_test

import (
	"context"
	"sync"
	"testing"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	threadID  = "t1"
	requestID = "11111111-1111-4111-8111-111111111111"
	runnerID  = "r1"
)

type memoryLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
}

func newLedger() *memoryLedger {
	return &memoryLedger{states: map[string]ledger.State{}}
}

func (l *memoryLedger) Do(
	_ context.Context,
	id string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, ledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) Append(
	_ context.Context,
	id string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) State(
	_ context.Context,
	id string,
) (
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *memoryLedger) appendLocked(
	id string,
	rows []ledger.Row,
) ledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.states[id] = state
	return state
}

type world struct {
	ledger      *memoryLedger
	missing     error
	connected   bool
	interrupted bool
	marked      []string
	ended       []string
	retractor   retractor.Retractor
}

func newWorld() (
	w *world,
) {
	w = &world{ledger: newLedger()}
	w.retractor = retractor.New(retractor.Deps{
		Record: func(
			context.Context,
			string,
		) (
			record.Record,
			error,
		) {
			return record.Record{ID: threadID}, w.missing
		},
		Holds:  lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()),
		Ledger: w.ledger,
		View: func(string) (
			table.View,
			bool,
		) {
			return table.View{Runner: model.Runner{ID: runnerID}}, true
		},
		Connected: func(string) bool { return w.connected },
		Interrupt: func(
			context.Context,
			model.Runner,
		) bool {
			return w.interrupted
		},
		MarkEnding: func(
			_ model.Runner,
			cause string,
		) bool {
			w.marked = append(w.marked, cause)
			return true
		},
		EndMarked: func(
			_ context.Context,
			runner model.Runner,
		) error {
			w.ended = append(w.ended, runner.ID)
			return nil
		},
	})
	return w
}

func (w *world) append(
	t *testing.T,
	kind ledger.Kind,
	turnID string,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func (w *world) state(
	t *testing.T,
) ledger.State {
	t.Helper()
	st, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	return st
}

func (w *world) queued(
	t *testing.T,
	delivery string,
) {
	t.Helper()
	w.append(t, ledger.KindUserMessage, "U-1", prompt.UserMessage{
		RequestID: requestID, Text: "rename it", Origin: prompt.OriginCrowbar, Delivery: delivery, RunnerID: runnerID,
	})
}

func (w *world) took(
	t *testing.T,
) {
	t.Helper()
	w.append(t, ledger.KindTurnStarted, "T-1", session.TurnStarted{RequestID: requestID, RunnerID: runnerID, Provider: "claude"})
}

func TestRetractorRetract_InterruptsTheTurnOfADeliveredPrompt(t *testing.T) {
	cases := []struct {
		name        string
		interrupted bool
		marked      []string
		ended       []string
	}{
		{"the provider takes the interrupt", true, nil, nil},
		{"the runner is stopped instead", false, []string{model.AgentExitStopped}, []string{runnerID}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			w.interrupted = tc.interrupted
			w.queued(t, prompt.DeliveryType)
			w.took(t)

			got, err := w.retractor.Retract(t.Context(), threadID, requestID, "tb1")

			require.NoError(t, err)
			assert.Equal(t, retractor.Result{State: retractor.OutcomeInterrupted, Text: "rename it"}, got)
			assert.Equal(t, tc.marked, w.marked)
			assert.Equal(t, tc.ended, w.ended)
			_, running := w.state(t).RunningTurn()
			assert.False(t, running)
		})
	}
}

func TestRetractorRetract_OfASettledPromptWhoseTurnClosedConflicts(t *testing.T) {
	w := newWorld()
	w.queued(t, prompt.DeliveryType)
	w.took(t)
	ended, err := prompt.EndTurn(w.state(t), prompt.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.retractor.Retract(t.Context(), threadID, requestID, "tb1")

	require.ErrorIs(t, err, problem.ErrConflict)
}

type repeatedCase struct {
	name   string
	before func(w *world, t *testing.T)
	take   func(w *world, t *testing.T, takeBack string) (retractor.Result, error)
	text   string
}

func (tc repeatedCase) run(t *testing.T) {
	w := newWorld()
	w.interrupted = true
	tc.before(w, t)
	taken, err := tc.take(w, t, "tb1")
	require.NoError(t, err)

	again, err := tc.take(w, t, "tb1")
	_, other := tc.take(w, t, "tb2")

	require.NoError(t, err)
	assert.Equal(t, taken, again)
	assert.Equal(t, tc.text, again.Text)
	require.ErrorIs(t, other, problem.ErrConflict)
	assert.Equal(t, ledgerprompt.Outcome{State: ledgerprompt.FateRetracted, TakeBack: "tb1"}, w.state(t).Outcome(requestID))
}

func (w *world) retract(
	t *testing.T,
	takeBack string,
) (
	retractor.Result,
	error,
) {
	t.Helper()
	return w.retractor.Retract(t.Context(), threadID, requestID, takeBack)
}

func (w *world) unqueue(
	t *testing.T,
	takeBack string,
) (
	retractor.Result,
	error,
) {
	t.Helper()
	return w.retractor.Unqueue(t.Context(), threadID, requestID, takeBack)
}

func (w *world) waits(
	t *testing.T,
) {
	t.Helper()
	rows, err := queue.Add(queue.Message{RequestID: requestID, Text: "rename it"})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, rows...)
	require.NoError(t, err)
}

func TestRetractor_TheSameTakeBackIsAnsweredTheSameAndAnotherConflicts(t *testing.T) {
	tests := []repeatedCase{
		{name: "waiting, taken out of the queue", before: (*world).waits, take: (*world).unqueue, text: "rename it"},
		{name: "waiting, taken back", before: (*world).waits, take: (*world).retract, text: "rename it"},
		{name: "sent, not taken yet", before: (*world).sent, take: (*world).retract, text: "rename it"},
		{name: "running", before: (*world).runs, take: (*world).retract, text: "rename it"},
		{name: "never came, taken out of the queue", before: (*world).neverCame, take: (*world).unqueue},
		{name: "never came, taken back", before: (*world).neverCame, take: (*world).retract},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func (w *world) sent(
	t *testing.T,
) {
	t.Helper()
	w.queued(t, prompt.DeliveryRestart)
}

func (w *world) runs(
	t *testing.T,
) {
	t.Helper()
	w.queued(t, prompt.DeliveryType)
	w.took(t)
}

func TestRegression_UnqueueNeverInterruptsAMessageThatLeftTheQueue(t *testing.T) {
	w := newWorld()
	w.queued(t, prompt.DeliveryType)
	w.took(t)

	_, err := w.retractor.Unqueue(t.Context(), threadID, requestID, "tb1")

	require.ErrorIs(t, err, submission.ErrWithProvider)
	_, running := w.state(t).RunningTurn()
	assert.True(t, running)
}

func TestRetractor_NothingIsWrittenDownForAThreadThatIsNotThere(t *testing.T) {
	w := newWorld()
	w.missing = record.ErrNotFound

	_, unqueued := w.unqueue(t, "tb1")
	_, retracted := w.retract(t, "tb1")

	require.ErrorIs(t, unqueued, record.ErrNotFound)
	require.ErrorIs(t, retracted, record.ErrNotFound)
	assert.Equal(t, prompt.FateUnknown, w.state(t).Outcome(requestID).State)
}

func (*world) neverCame(
	*testing.T,
) {
}

func TestRetractor_ATakeBackIsWrittenDownBeforeItsMessageCame(t *testing.T) {
	takes := map[string]func(*world, *testing.T, string) (retractor.Result, error){
		"taken out of the queue": (*world).unqueue,
		"taken back":             (*world).retract,
	}
	for name, take := range takes {
		t.Run(name, func(t *testing.T) {
			w := newWorld()

			taken, err := take(w, t, "tb1")

			require.NoError(t, err)
			assert.Equal(t, retractor.Result{State: retractor.OutcomeRetracted}, taken)
			assert.Equal(t, ledgerprompt.Outcome{State: prompt.FateRetracted, TakeBack: "tb1"}, w.state(t).Outcome(requestID))
			late, err := queue.Add(queue.Message{RequestID: requestID, Text: "rename it"})
			require.NoError(t, err)
			_, _, err = w.ledger.Append(t.Context(), threadID, late...)
			require.NoError(t, err)
			assert.Empty(t, w.state(t).Queue().Waiting())
		})
	}
}
