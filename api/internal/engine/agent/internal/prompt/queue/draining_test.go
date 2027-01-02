package queue_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func TestDrain_SendsTheOldestAsItWasWritten(t *testing.T) {
	w := newWorld(t, "q1", "q2")

	sent, err := w.queue.Drain(t.Context(), threadID)

	require.NoError(t, err)
	assert.True(t, sent)
	assert.Equal(t, []ledgerqueue.Message{{RequestID: "q1", Text: "text of q1", Person: true, RetryOf: "before q1"}}, w.delivered)
	assert.Equal(t, []string{"q2"}, w.waiting())
	again, err := w.queue.Drain(t.Context(), threadID)
	require.NoError(t, err)
	assert.False(t, again, "the first one is still on its way")
}

func TestDrain_LeavesTheQueueAloneWhileNobodyCanTakeIt(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(w *world)
	}{
		{"the terminal waits for a person", func(w *world) { w.atTerminal = true }},
		{"the thread is not there yet", func(w *world) { w.state = record.StatePending }},
		{"the thread could not be made", func(w *world) { w.state = record.StateFailed }},
		{"the thread is shown in its terminal", func(w *world) { w.surface = model.SurfaceTerminal }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t, "q1")
			tt.prepare(w)

			sent, err := w.queue.Drain(t.Context(), threadID)

			require.NoError(t, err)
			assert.False(t, sent)
			assert.Empty(t, w.delivered)
			assert.Empty(t, w.hold())
		})
	}
}

func TestDrain_AFailureStopsTheQueueAndSaysWhy(t *testing.T) {
	refused := problem.New(problem.Conflict, "the thread it mentions was removed")
	tests := []struct {
		name     string
		delivers error
		recorded string
		want     ledgerqueue.Hold
	}{
		{"refused before it was recorded", refused, "", ledgerqueue.Hold{Reason: string(problem.Conflict), Detail: "the thread it mentions was removed"}},
		{"never taken by the agent", refused, ledgerprompt.ReasonNotStarted, ledgerqueue.Hold{Reason: string(problem.Conflict), Detail: "the thread it mentions was removed"}},
		{"stopped by a person while it started", record.ErrStopped, "", ledgerqueue.Hold{Reason: ledgerprompt.ReasonStopped}},
		{"at rest and still refused as busy", submission.ErrBusy, "", ledgerqueue.Hold{Reason: string(problem.ChatBusy)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t, "q1", "q2")
			w.delivers, w.reason = tt.delivers, tt.recorded

			_, err := w.queue.Drain(t.Context(), threadID)

			require.ErrorIs(t, err, tt.delivers)
			waiting := w.st.Queue().Waiting()
			require.Len(t, waiting, 2)
			assert.Equal(t, "text of q1", waiting[0].Text)
			hold := w.hold()
			assert.Equal(t, waiting[0].RequestID, hold.RequestID)
			assert.Equal(t, tt.want.Reason, hold.Reason)
			assert.Contains(t, hold.Detail, tt.want.Detail)
			assert.NotContains(t, hold.Detail, "thread:", "a person reads this")
		})
	}
}

func TestDrain_WhatAPersonStoppedIsNotPutBack(t *testing.T) {
	w := newWorld(t, "q1", "q2")
	w.delivers, w.reason = submission.ErrBusy, ledgerprompt.ReasonStopped

	_, err := w.queue.Drain(t.Context(), threadID)

	require.Error(t, err)
	assert.Equal(t, []string{"q2"}, w.waiting())
	assert.Empty(t, w.hold())
}

func TestDrain_ADaemonThatCloses_KeepsTheMessageForAfterTheRestart(t *testing.T) {
	w := newWorld(t, "q1")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	w.delivers = ctx.Err()

	_, err := w.queue.Drain(ctx, threadID)

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, []string{"q1"}, w.waiting())
	assert.Equal(t, ledgerprompt.ReasonDaemonRestart, w.hold().Reason)
}

func TestDrain_WhatAnotherDrainTookIsLeftAlone(t *testing.T) {
	w := newWorld(t, "q1")
	w.delivers, w.reason = submission.ErrRequestIDConflict, ledgerprompt.ReasonNotStarted

	_, err := w.queue.Drain(t.Context(), threadID)

	require.ErrorIs(t, err, submission.ErrRequestIDConflict)
	assert.Empty(t, w.waiting())
}
