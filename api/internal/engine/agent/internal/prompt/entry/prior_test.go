package entry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func kept(
	*testing.T,
	*memoryLedger,
) {
}

func settledFor(reason string) func(*testing.T, *memoryLedger) {
	return func(
		t *testing.T,
		l *memoryLedger,
	) {
		t.Helper()
		rows, err := prompt.Settle(state(t, l), func(prompt.Prompt) bool { return true }, reason)
		require.NoError(t, err)
		_, _, err = l.Append(t.Context(), threadID, rows...)
		require.NoError(t, err)
	}
}

func TestPrior_ClassifiesAKnownRequestID(t *testing.T) {
	tests := []struct {
		name       string
		prepare    func(*testing.T, *memoryLedger)
		request    string
		text       string
		wantReplay bool
		wantErr    error
	}{
		{"unknown id is fresh", kept, "other", "hello", false, nil},
		{"same text replays", kept, requestID, "hello", true, nil},
		{"other text conflicts", kept, requestID, "different", false, submission.ErrRequestIDConflict},
		{"settled prompt conflicts", settledFor(prompt.ReasonRetracted), requestID, "hello", false, submission.ErrRequestIDConflict},
		{"a prompt whose session was lost is fresh", settledFor(prompt.ReasonSessionLost), requestID, "hello", false, nil},
		{"other text after a lost session conflicts", settledFor(prompt.ReasonSessionLost), requestID, "different", false, submission.ErrRequestIDConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			appendMessage(t, l, pendingMessage())
			tc.prepare(t, l)

			_, replay, err := entry.Prior(state(t, l), tc.request, tc.text)

			assert.Equal(t, tc.wantReplay, replay)
			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
