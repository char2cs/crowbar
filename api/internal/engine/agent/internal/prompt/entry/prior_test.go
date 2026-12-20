package entry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestPriorClassifiesAKnownRequestID(t *testing.T) {
	tests := []struct {
		name       string
		settle     bool
		request    string
		text       string
		wantReplay bool
		wantErr    error
	}{
		{"unknown id is fresh", false, "other", "hello", false, nil},
		{"same text replays", false, world.RequestA, "hello", true, nil},
		{"other text conflicts", false, world.RequestA, "different", false, submission.ErrRequestIDConflict},
		{"settled prompt conflicts", true, world.RequestA, "hello", false, submission.ErrRequestIDConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Append(t, ledger.KindUserMessage, "U-1", prompt.UserMessage{
				RequestID: world.RequestA, Text: "hello", Origin: prompt.OriginCrowbar,
				Delivery: prompt.DeliveryRestart, RunnerID: world.RunnerOne,
			})
			if tc.settle {
				w.SettledPrompt(t)
			}

			_, replay, err := entry.Prior(w.State(t), tc.request, tc.text)

			assert.Equal(t, tc.wantReplay, replay)
			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
