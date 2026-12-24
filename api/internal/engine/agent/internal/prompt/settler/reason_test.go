package settler_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettlerFail_RecordsTheReasonTheCauseImplies(t *testing.T) {
	tests := []struct {
		name  string
		cause error
		want  string
	}{
		{"session lost", fmt.Errorf("x: %w", submission.ErrSessionLost), prompt.ReasonSessionLost},
		{"stopped", record.ErrStopped, prompt.ReasonStopped},
		{
			"the agent never started",
			fmt.Errorf("x: %w", supplier.NewNotStarted(problem.AgentNotStarted, "gone", errors.New("boom"))),
			prompt.ReasonNotStarted,
		},
		{"anything else", errors.New("boom"), prompt.ReasonDeliveryFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			pendingOn(t, l, runnerID)

			got := newSettler(l, "").Fail(t.Context(), threadID, requestID, tc.cause)

			require.Equal(t, tc.cause, got)
			st, err := l.State(t.Context(), threadID)
			require.NoError(t, err)
			receipt, ok := st.Receipt(requestID)
			require.True(t, ok)
			assert.Equal(t, tc.want, receipt.Reason)
		})
	}
}
