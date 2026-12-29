package desk_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

var errStoreDown = errors.New("store is down")

type failingLedger struct{ ledgerport.Ledger }

func (failingLedger) Do(
	context.Context,
	string,
	func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	return nil, ledger.State{}, errStoreDown
}

func wrapFailing(
	store *memoryLedger,
) ledgerport.Ledger {
	return failingLedger{Ledger: store}
}

func (w *deskWorld) closeElsewhere() {
	w.t.Helper()
	state, err := w.ledger.State(w.t.Context(), threadID)
	require.NoError(w.t, err)
	rows, err := prompt.ResolveAsk(state, choiceOne, prompt.ResolutionAnswered, nil)
	require.NoError(w.t, err)
	_, _, err = w.ledger.Append(w.t.Context(), threadID, rows...)
	require.NoError(w.t, err)
}

type answerCase struct {
	name     string
	answered bool
	closed   bool
	choiceID string
	wantErr  error
	pending  bool
}

func (tc answerCase) check(
	t *testing.T,
) {
	w := newDeskWorld(t)
	w.hold(threadID, choiceOne, runnerOne)
	if tc.answered {
		require.NoError(t, w.answerOne())
	}
	if tc.closed {
		w.closeElsewhere()
	}

	err := w.desk.Answer(t.Context(), threadID, tc.choiceID, []byte(answered), []string{allowOption})

	require.ErrorIs(t, err, tc.wantErr)
	assert.Equal(t, tc.pending, w.unresolved())
}

func TestAnswerDeskAnswer(t *testing.T) {
	cases := []answerCase{
		{name: "a held prompt", choiceID: choiceOne},
		{name: "a prompt nobody holds", choiceID: choiceTwo, wantErr: answer.ErrNotWaiting, pending: true},
		{name: "a prompt already answered", answered: true, choiceID: choiceOne, wantErr: answer.ErrNotWaiting},
		{name: "a prompt the transcript closed elsewhere", closed: true, choiceID: choiceOne, wantErr: answer.ErrNotPending},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestAnswerDeskAnswerReportsAFailedWriteAndKeepsTheRelayWaiting(t *testing.T) {
	w := newDeskWorldOver(t, wrapFailing)
	w.hold(threadID, choiceOne, runnerOne)

	err := w.answerOne()

	require.ErrorIs(t, err, errStoreDown)
	assert.True(t, w.desk.Holds(choiceOne))
}

func TestAnswerDeskAnswerIsRefusedWhenTheRunnerEndsWhileItIsRecorded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newGatedLedger()
		w := newDeskWorldOver(t, gate.over)
		w.hold(threadID, choiceOne, runnerOne)
		answering := make(chan error, 1)
		go func() {
			answering <- w.answerOne()
		}()
		gate.waitEntered()

		w.desk.ReleaseRunner(runnerOne)
		gate.open()

		require.ErrorIs(t, <-answering, answer.ErrNotWaiting)
		assert.True(t, w.unresolved())
	})
}

func TestAnswerDeskAnswerGoesToThePromptHeldAfterAReopen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newGatedLedger()
		w := newDeskWorldOver(t, gate.over)
		w.hold(threadID, choiceOne, runnerOne)
		answering := make(chan error, 1)
		go func() {
			answering <- w.answerOne()
		}()
		gate.waitEntered()
		reopened := w.desk.Hold(answerport.Prompt{ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerOne})
		waiting := await(t.Context(), reopened)
		synctest.Wait()

		gate.open()

		require.NoError(t, <-answering)
		got := <-waiting
		require.NoError(t, got.err)
		assert.Equal(t, answered, string(got.stdout))
	})
}
