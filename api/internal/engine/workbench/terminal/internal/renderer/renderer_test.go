package renderer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		call func(r renderer.Renderer) bool
	}{
		{name: "builds a screen", call: func(r renderer.Renderer) bool {
			scr, _ := r.NewScreen(10, 3, 0)
			defer scr.Close()
			return scr.Live()
		}},
		{name: "builds an emitter", call: func(r renderer.Renderer) bool { return r.NewEmitter() != nil }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.True(t, tt.call(renderer.New())) })
	}
}
