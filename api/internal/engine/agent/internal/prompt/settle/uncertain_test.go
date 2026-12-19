package settle_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
)

func TestUncertainAlwaysRefusesWithTheUnknownOutcome(t *testing.T) {
	tests := []struct {
		name  string
		cause error
	}{
		{"with a cause", errors.New("boom")},
		{"without a cause", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorIs(t, settle.Uncertain(t.Context(), "stage", tc.cause), refusal.ErrOutcomeUnknown)
		})
	}
}
