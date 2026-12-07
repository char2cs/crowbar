package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestKnownSurface(t *testing.T) {
	tests := []struct {
		surface string
		want    bool
	}{
		{"", true},
		{thread.SurfaceChat, true},
		{thread.SurfaceTerminal, true},
		{"voice", false},
		{"Chat", false},
	}
	for _, tc := range tests {
		t.Run(tc.surface, func(t *testing.T) {
			assert.Equal(t, tc.want, thread.KnownSurface(tc.surface))
		})
	}
}
