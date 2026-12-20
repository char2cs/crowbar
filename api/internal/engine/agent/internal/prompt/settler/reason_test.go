package settler_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
)

func TestSettleFailRecordsTheReasonTheCauseImplies(t *testing.T) {
	tests := []struct {
		name  string
		cause error
		want  string
	}{
		{"session lost", fmt.Errorf("x: %w", submission.ErrSessionLost), prompt.ReasonSessionLost},
		{"stopped", record.ErrStopped, prompt.ReasonStopped},
		{"anything else", errors.New("boom"), prompt.ReasonDeliveryFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Append(t, ledger.KindUserMessage, "U-1", prompt.UserMessage{
				RequestID: world.RequestA, Text: "hello", Origin: prompt.OriginCrowbar,
				Delivery: prompt.DeliveryRestart, RunnerID: world.RunnerOne,
			})
			settler := settle.New(settle.Deps{Ledger: w.Ledger, Runners: w.Live, Launches: w.Live})

			got := settler.Fail(t.Context(), world.ThreadID, world.RequestA, tc.cause)

			require.Equal(t, tc.cause, got)
			assert.Equal(t, tc.want, w.Pending(t).Reason)
		})
	}
}
