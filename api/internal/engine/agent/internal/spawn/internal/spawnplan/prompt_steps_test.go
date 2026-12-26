package spawnplan_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestPromptSteps_AbsentCapabilityIsReportedAsAbsent(t *testing.T) {
	tests := []struct {
		name string
		d    *descriptor.Descriptor
	}{
		{name: "no prompt_submit block", d: probe(t, "")},
		{name: "nil descriptor", d: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, fresh := spawnplan.FreshPromptSteps(tc.d)
			_, resume := spawnplan.ResumePromptSteps(tc.d)

			assert.False(t, fresh)
			assert.False(t, resume)
		})
	}
}
