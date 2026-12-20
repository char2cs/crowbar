package entry_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestRecorderRefusals(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		prepare func(*testing.T, *world.World)
		entry   ledger.Entry
		wantErr error
	}{
		{
			"admit hook refuses",
			func(*testing.T, *world.World) {},
			ledger.Entry{Delivery: prompt.DeliveryType, Admit: func(ledger.State) error { return boom }},
			boom,
		},
		{
			"same request id again",
			func(t *testing.T, w *world.World) { w.Append(t, ledger.KindUserMessage, "U-1", pendingMessage()) },
			ledger.Entry{Delivery: prompt.DeliveryType, Text: "hello"},
			submission.ErrRequestIDConflict,
		},
		{
			"restart delivery while another prompt is pending",
			func(t *testing.T, w *world.World) { w.Append(t, ledger.KindUserMessage, "U-1", pendingMessage()) },
			ledger.Entry{Delivery: prompt.DeliveryRestart, RequestID: "other", Text: "next"},
			submission.ErrBusy,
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
