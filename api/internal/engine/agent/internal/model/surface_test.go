package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestKnownSurface(t *testing.T) {
	tests := []struct {
		surface string
		want    bool
	}{
		{"", true},
		{model.SurfaceChat, true},
		{model.SurfaceTerminal, true},
		{"voice", false},
		{"Chat", false},
	}
	for _, tc := range tests {
		t.Run(tc.surface, func(t *testing.T) {
			assert.Equal(t, tc.want, model.KnownSurface(tc.surface))
		})
	}
}
