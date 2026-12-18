package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func TestKnownSurface(t *testing.T) {
	tests := []struct {
		surface string
		want    bool
	}{
		{"", true},
		{record.SurfaceChat, true},
		{record.SurfaceTerminal, true},
		{"voice", false},
		{"Chat", false},
	}
	for _, tc := range tests {
		t.Run(tc.surface, func(t *testing.T) {
			assert.Equal(t, tc.want, record.KnownSurface(tc.surface))
		})
	}
}
