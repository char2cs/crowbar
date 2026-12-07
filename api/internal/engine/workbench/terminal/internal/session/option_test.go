package session

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithTheme(t *testing.T) {
	tests := []struct {
		name string
		bg   color.Color
		fg   color.Color
	}{
		{name: "both colors", bg: color.Black, fg: color.White},
		{name: "background only", bg: color.Black},
		{name: "none"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newSpawnParams(0, 0, 0, []Option{WithTheme(tt.bg, tt.fg)})

			assert.Equal(t, tt.bg, p.ThemeBg)
			assert.Equal(t, tt.fg, p.ThemeFg)
		})
	}
}
