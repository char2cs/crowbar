package screen_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
)

type inputStub struct{ screen.Input }

func TestScreen_Live(t *testing.T) {
	tests := []struct {
		name   string
		screen screen.Screen
		want   bool
	}{
		{name: "empty", screen: screen.Screen{}, want: false},
		{name: "with a model", screen: screen.Screen{Input: inputStub{}}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.screen.Live())
		})
	}
}
