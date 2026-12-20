package guard_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestGuardReplay(t *testing.T) {
	tests := []struct {
		name     string
		runnerID string
		request  string
		text     string
		wantDone bool
		wantErr  error
	}{
		{"a fresh request", world.RunnerOne, "other", "hello", false, nil},
		{"the same request again", world.RunnerOne, world.RequestA, "hello", true, nil},
		{"the same id with other text", world.RunnerOne, world.RequestA, "changed", true, submission.ErrRequestIDConflict},
		{"its carrier is still launching", "booting", world.RequestA, "hello", true, record.ErrNoLiveRunner},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			defer w.Live.BeginLaunch("booting")()
			w.Append(t, ledger.KindUserMessage, "U-1", prompt.UserMessage{
				RequestID: world.RequestA, Text: "hello", Origin: prompt.OriginCrowbar,
				Delivery: prompt.DeliveryRestart, RunnerID: tc.runnerID,
			})

			got, done, err := newGuard(w).Replay(t.Context(), world.ThreadID, tc.request, tc.text)

			assert.Equal(t, tc.wantDone, done)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			if done {
				assert.Equal(t, world.RunnerOne, got.RunnerID)
				assert.Equal(t, world.Session, got.TerminalSessionID)
			}
		})
	}
}
