package serve_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/conform/internal/serve"
)

func TestResumes(t *testing.T) {
	resumes := serve.NewResumes(shippedDescriptor(t, claude))

	arg, declared := resumes.ResumeArg()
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
			_, refused := resumes.RefusedResume(tc.code, tc.screen)
			assert.Equal(t, tc.want, refused)
		})
	}
}
