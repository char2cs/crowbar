package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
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
			_, fresh := spawn.FreshPromptSteps(tc.d)
			_, resume := spawn.ResumePromptSteps(tc.d)

			assert.False(t, fresh)
			assert.False(t, resume)
		})
	}
}
