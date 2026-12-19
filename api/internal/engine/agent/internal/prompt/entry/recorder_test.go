package entry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestRecorderRecordsAPendingPrompt(t *testing.T) {
	tests := []struct {
		name         string
		entry        entry.Entry
		wantDispatch string
	}{
		{"dispatch equal to the text is dropped", entry.Entry{Text: "hi", Dispatch: "hi"}, ""},
		{"a distinct dispatch is kept", entry.Entry{Text: "hi", Dispatch: "/hi"}, "/hi"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			tc.entry.ThreadID, tc.entry.RequestID = world.ThreadID, world.RequestA
			tc.entry.Delivery, tc.entry.Carrier = ledger.DeliveryType, world.RunnerOne

			_, err := entry.NewRecorder(w.Ledger).Record(t.Context(), tc.entry)

			require.NoError(t, err)
			got := w.Pending(t)
			assert.Equal(t, ledger.PromptStatusPending, got.Status)
			assert.Equal(t, tc.entry.Text, got.Text)
			assert.Equal(t, tc.wantDispatch, got.Dispatch)
			assert.Equal(t, world.RunnerOne, got.RunnerID)
		})
	}
}

func pendingMessage() ledger.UserMessage {
	return ledger.UserMessage{
		RequestID: world.RequestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryType, RunnerID: world.RunnerOne,
	}
}
