package entry_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/stretchr/testify/assert"
)

func TestRecorderRefusals(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		prepare func(*testing.T, *world.World)
		entry   entry.Entry
		wantErr error
	}{
		{
			"admit hook refuses",
			func(*testing.T, *world.World) {},
			entry.Entry{Delivery: ledger.DeliveryType, Admit: func(ledger.State) error { return boom }},
			boom,
		},
		{
			"same request id again",
			func(t *testing.T, w *world.World) { w.Append(t, ledger.KindUserMessage, "U-1", pendingMessage()) },
			entry.Entry{Delivery: ledger.DeliveryType, Text: "hello"},
			refusal.ErrRequestIDConflict,
		},
		{
			"restart delivery while another prompt is pending",
			func(t *testing.T, w *world.World) { w.Append(t, ledger.KindUserMessage, "U-1", pendingMessage()) },
			entry.Entry{Delivery: ledger.DeliveryRestart, RequestID: "other", Text: "next"},
			refusal.ErrBusy,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			tc.prepare(t, w)
			tc.entry.ThreadID = world.ThreadID
			if tc.entry.RequestID == "" {
				tc.entry.RequestID = world.RequestA
			}

			_, err := entry.NewRecorder(w.Ledger).Record(t.Context(), tc.entry)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
