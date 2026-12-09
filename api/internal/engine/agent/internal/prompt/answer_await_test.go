package prompt_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnswerDeskAwaitReturnsAnAnswerThatCameFirst(t *testing.T) {
	w := newDeskWorld(t)
	w.hold(threadID, choiceOne, runnerOne)
	require.NoError(t, w.answerOne())

	stdout, err := w.desk.Await(t.Context(), choiceOne)

	require.NoError(t, err)
	assert.Equal(t, answered, string(stdout))
	assert.False(t, w.desk.Holds(choiceOne))
}

func TestAnswerDeskAwaitWakesWhenTheAnswerArrives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		w.hold(threadID, choiceOne, runnerOne)
		waiting := w.await(t.Context())
		synctest.Wait()

		require.NoError(t, w.answerOne())

		got := <-waiting
		require.NoError(t, got.err)
		assert.Equal(t, answered, string(got.stdout))
	})
}

func TestAnswerDeskAwaitIsEmptyForAPromptNobodyHolds(t *testing.T) {
	w := newDeskWorld(t)

	stdout, err := w.desk.Await(t.Context(), choiceOne)

	require.NoError(t, err)
	assert.Empty(t, stdout)
}

func TestAnswerDeskAwaitForgetsAnAnswerOnceItsRetentionPassed(t *testing.T) {
	w := newDeskWorld(t)
	w.hold(threadID, choiceOne, runnerOne)
	require.NoError(t, w.answerOne())
	w.clock.advance(2 * time.Minute)

	stdout, err := w.desk.Await(t.Context(), choiceOne)

	require.NoError(t, err)
	assert.Empty(t, stdout)
}

func TestAnswerDeskAwaitClosesThePromptAsProceededWhenItsBudgetRunsOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		w.hold(threadID, choiceOne, runnerOne)
		waiting := w.await(t.Context())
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
		w.hold(threadID, choiceOne, runnerOne)
		ctx, cancel := context.WithCancel(t.Context())
		waiting := w.await(ctx)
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
		w.hold(threadID, choiceOne, runnerOne)
		waiting := w.await(t.Context())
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
