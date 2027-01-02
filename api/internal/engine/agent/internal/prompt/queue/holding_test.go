package queue_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func TestOnBoot_HoldsOnlyAQueueThatWaits(t *testing.T) {
	tests := []struct {
		name   string
		queued []string
		want   string
	}{
		{"nothing waits", nil, ""},
		{"a message waits", []string{"q1"}, ledgerprompt.ReasonDaemonRestart},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t, tt.queued...)

			require.NoError(t, w.queue.OnBoot(t.Context()))

			assert.Equal(t, tt.want, w.hold().Reason)
		})
	}
}

func TestOnBoot_KeepsTheReasonAQueueWasHeldForBefore(t *testing.T) {
	w := newWorld(t, "q1")
	w.delivers = submission.ErrSessionLost
	_, err := w.queue.Drain(t.Context(), threadID)
	require.Error(t, err)
	before := w.hold()

	require.NoError(t, w.queue.OnBoot(t.Context()))

	assert.Equal(t, before, w.hold())
}

func TestRelease_LetsAHeldQueueGoOn(t *testing.T) {
	w := newWorld(t, "q1")
	require.NoError(t, w.queue.OnBoot(t.Context()))

	require.NoError(t, w.queue.Release(t.Context(), threadID))
	require.NoError(t, w.queue.Release(t.Context(), threadID))

	assert.Empty(t, w.hold())
	sent, err := w.queue.Drain(t.Context(), threadID)
	require.NoError(t, err)
	assert.True(t, sent)
}
