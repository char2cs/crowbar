package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestConformResumes(t *testing.T) {
	runtime, err := agent.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, claude))
	require.NoError(t, err)

	arg, declared := runtime.Resumes.ResumeArg()
	assert.True(t, declared)
	assert.Equal(t, "--resume {id}", arg)

	tests := []struct {
		name   string
		code   int
		screen string
		want   bool
	}{
		{"declared exit and needle", 1, "Error: No conversation found with session ID abc", true},
		{"other exit code", 2, "No conversation found with session ID abc", false},
		{"no needle", 1, "something else", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, refused := runtime.Resumes.RefusedResume(tc.code, tc.screen)
			assert.Equal(t, tc.want, refused)
		})
	}
}
