package desk_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

type abandonCase struct {
	name        string
	decided     bool
	released    bool
	wantPending bool
}

func (tc abandonCase) check(
	t *testing.T,
) {
	w := newDeskWorld(t)
	held := w.hold(threadID, choiceOne, runnerOne)
	if tc.decided {
		require.NoError(t, w.answerOne())
	}
	if tc.released {
		w.desk.ReleaseRunner(runnerOne)
	}

	<-await(gone(t), held)

	assert.False(t, w.desk.Holds(choiceOne))
	assert.Equal(t, tc.wantPending, w.unresolved())
}

func TestAnswerDeskAwaitOfACallerThatIsGone(t *testing.T) {
	cases := []abandonCase{
		{name: "an undecided prompt closes as proceeded"},
		{name: "a decided prompt is already closed", decided: true},
		{name: "a prompt nobody holds is left alone", released: true, wantPending: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestAnswerDeskAwaitReturnsAnAnswerThatCameFirst(t *testing.T) {
	w := newDeskWorld(t)
	held := w.hold(threadID, choiceOne, runnerOne)
	require.NoError(t, w.answerOne())

	stdout, err := held.Await(t.Context())

	require.NoError(t, err)
	assert.Equal(t, answered, string(stdout))
	assert.False(t, w.desk.Holds(choiceOne))
}

func TestAnswerDeskAwaitWakesWhenTheAnswerArrives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		held := w.hold(threadID, choiceOne, runnerOne)
		waiting := await(t.Context(), held)
		synctest.Wait()

		require.NoError(t, w.answerOne())

		got := <-waiting
		require.NoError(t, got.err)
		assert.Equal(t, answered, string(got.stdout))
	})
}

func TestAnswerDeskAwaitIsEmptyForAReleasedPrompt(t *testing.T) {
	w := newDeskWorld(t)
	held := w.hold(threadID, choiceOne, runnerOne)
	w.desk.ReleaseRunner(runnerOne)

	stdout, err := held.Await(t.Context())

	require.NoError(t, err)
	assert.Empty(t, stdout)
}

func TestAnswerDeskAwaitForgetsAnAnswerOnceItsRetentionPassed(t *testing.T) {
	w := newDeskWorld(t)
	held := w.hold(threadID, choiceOne, runnerOne)
	require.NoError(t, w.answerOne())
	w.clock.advance(2 * time.Minute)

	stdout, err := held.Await(t.Context())

	require.NoError(t, err)
	assert.Empty(t, stdout)
}

func TestAnswerDeskAwaitClosesThePromptAsProceededWhenItsBudgetRunsOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		held := w.hold(threadID, choiceOne, runnerOne)
		waiting := await(t.Context(), held)
		synctest.Wait()

		w.clock.expire()

		got := <-waiting
		require.NoError(t, got.err)
		assert.Empty(t, got.stdout)
		assert.False(t, w.desk.Holds(choiceOne))
		assert.False(t, w.unresolved())
	})
}

func TestAnswerDeskAwaitAbandonsThePromptWhenItsCallerGoesAway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		held := w.hold(threadID, choiceOne, runnerOne)
		ctx, cancel := context.WithCancel(t.Context())
		waiting := await(ctx, held)
		synctest.Wait()

		cancel()

		got := <-waiting
		require.ErrorIs(t, got.err, context.Canceled)
		assert.False(t, w.desk.Holds(choiceOne))
		assert.False(t, w.unresolved())
	})
}

func TestAnswerDeskAwaitWaitsForAnAnswerBeingRecordedWhenItsBudgetRunsOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newGatedLedger()
		w := newDeskWorldOver(t, gate.over)
		held := w.hold(threadID, choiceOne, runnerOne)
		waiting := await(t.Context(), held)
		answering := make(chan error, 1)
		go func() {
			answering <- w.answerOne()
		}()
		gate.waitEntered()
		synctest.Wait()

		w.clock.expire()
		synctest.Wait()
		gate.open()

		require.NoError(t, <-answering)
		got := <-waiting
		require.NoError(t, got.err)
		assert.Equal(t, answered, string(got.stdout))
	})
}

func (w *deskWorld) requireAnswerReaches(
	live answerport.Waiter,
) {
	w.t.Helper()
	require.True(w.t, w.unresolved())
	require.NoError(w.t, w.answerOne())
	got := <-await(w.t.Context(), live)
	require.NoError(w.t, got.err)
	require.Equal(w.t, answered, string(got.stdout))
}

func TestRegression_ADeliveryThatWaitsLateDoesNotTakeTheAnswerOfTheNextOne(t *testing.T) {
	w := newDeskWorld(t)
	first := w.hold(threadID, choiceOne, runnerOne)
	second := w.holdAgain(threadID, choiceOne, runnerOne)
	require.NoError(t, w.answerOne())

	late := <-await(t.Context(), first)
	live := <-await(t.Context(), second)

	require.NoError(t, late.err)
	assert.Empty(t, late.stdout)
	require.NoError(t, live.err)
	assert.Equal(t, answered, string(live.stdout))
}

func TestRegression_ADeliveryWhoseCallerIsGoneLeavesTheNextOneWaiting(t *testing.T) {
	w := newDeskWorld(t)
	first := w.hold(threadID, choiceOne, runnerOne)
	second := w.holdAgain(threadID, choiceOne, runnerOne)

	<-await(gone(t), first)

	w.requireAnswerReaches(second)
}

func TestRegression_AQuestionDeliveredAgainWhileItsCallerLeavesStaysOpen(t *testing.T) {
	gate := newGatedLedger()
	w := newDeskWorldOver(t, gate.over)
	leaving := await(gone(t), w.hold(threadID, choiceOne, runnerOne))
	gate.waitEntered()
	second := w.holdAgain(threadID, choiceOne, runnerOne)

	gate.open()
	<-leaving

	w.requireAnswerReaches(second)
}

func TestRegression_ABudgetThatRunsOutWhileTheQuestionIsDeliveredAgainLeavesItOpen(t *testing.T) {
	w := newDeskWorld(t)
	first := w.hold(threadID, choiceOne, runnerOne)
	second := w.desk.Hold(answerport.Prompt{ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerOne})
	w.clock.expire()

	<-await(t.Context(), first)
	second.Keep()

	w.requireAnswerReaches(second)
}
