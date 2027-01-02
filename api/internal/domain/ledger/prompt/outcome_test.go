package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
)

func TestPromptOutcome(t *testing.T) {
	tests := []struct {
		name    string
		receipt prompt.Prompt
		want    prompt.Outcome
	}{
		{name: "pending", receipt: prompt.Prompt{Status: prompt.StatusPending}, want: prompt.Outcome{State: prompt.FatePending}},
		{name: "delivered", receipt: prompt.Prompt{Status: prompt.StatusDelivered}, want: prompt.Outcome{State: prompt.FateDelivered}},
		{
			name:    "delivered, then its turn was taken back",
			receipt: prompt.Prompt{Status: prompt.StatusDelivered, Interrupted: true, TakeBack: "tb"},
			want:    prompt.Outcome{State: prompt.FateRetracted, TakeBack: "tb"},
		},
		{name: "consumed", receipt: prompt.Prompt{Status: prompt.StatusSettled, Consumed: true}, want: prompt.Outcome{State: prompt.FateConsumed}},
		{
			name:    "failed",
			receipt: prompt.Prompt{Status: prompt.StatusSettled, Reason: prompt.ReasonRunnerExited},
			want:    prompt.Outcome{State: prompt.FateFailed},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.receipt.Outcome())
		})
	}
}
