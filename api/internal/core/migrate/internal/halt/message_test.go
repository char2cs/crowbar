package halt

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func TestMessage(t *testing.T) {
	tests := []struct {
		reason Reason
		want   string
	}{
		{reason: StepFailed, want: `migration step 2 "b" failed: boom`},
		{reason: IOFailed, want: `migration step 2 "b" failed: boom`},
		{reason: PlanFailed, want: `migration step 2 "b" could not be planned: boom`},
		{reason: Preflight, want: `migration step 2 "b" cannot run: boom`},
		{reason: NoImpl, want: `migration step 2 "b" cannot run: boom`},
		{reason: VerifyFailed, want: `migration step 2 "b" failed verification: boom`},
	}
	for _, tc := range tests {
		t.Run(string(tc.reason), func(t *testing.T) {
			got := Message(tc.reason, step.Step{Number: 2, Name: "b"}, errors.New("boom"))

			assert.Equal(t, tc.want, got)
		})
	}
}
