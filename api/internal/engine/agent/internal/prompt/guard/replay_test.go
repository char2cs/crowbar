package guard_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGuardReplay(t *testing.T) {
	tests := []struct {
		name     string
		runner   string
		request  string
		text     string
		wantDone bool
		want     submission.Submission
		wantErr  error
	}{
		{"a fresh request", runnerID, "other", "hello", false, submission.Submission{}, nil},
		{"the same request again", runnerID, requestID, "hello", true, submission.Submission{RunnerID: runnerID, TerminalSessionID: terminal}, nil},
		{"the same id with other text", runnerID, requestID, "changed", true, submission.Submission{}, submission.ErrRequestIDConflict},
		{"its carrier is still launching", "booting", requestID, "hello", true, submission.Submission{}, record.ErrNoLiveRunner},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			pendingReceipt(t, l, tc.runner)

			got, done, err := newGuard(l).Replay(t.Context(), threadID, tc.request, tc.text)

			assert.Equal(t, tc.wantDone, done)
			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want.RunnerID, got.RunnerID)
			assert.Equal(t, tc.want.TerminalSessionID, got.TerminalSessionID)
		})
	}
}
