package submission_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/stretchr/testify/assert"
)

func TestUncertain_ReportsTheUnknownOutcomeWhateverTheCause(t *testing.T) {
	cases := map[string]error{
		"with a cause":    assert.AnError,
		"without a cause": nil,
	}
	for name, cause := range cases {
		t.Run(name, func(t *testing.T) {
			assert.ErrorIs(t, submission.Uncertain(t.Context(), "stage", cause), submission.ErrOutcomeUnknown)
		})
	}
}
