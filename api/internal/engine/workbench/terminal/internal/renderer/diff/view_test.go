package diff

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
)

func TestViewOf(t *testing.T) {
	tests := []struct {
		name   string
		screen func(t *testing.T) screen.Screen
		want   bool
	}{
		{
			name:   "an observable model yields a view",
			screen: observableScreen,
			want:   true,
		},
		{
			name:   "a screen without an observable model yields none",
			screen: func(*testing.T) screen.Screen { return screen.Screen{} },
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := viewOf(tt.screen(t))

			assert.Equal(t, tt.want, ok)
		})
	}
}

func observableScreen(
	t *testing.T,
) screen.Screen {
	t.Helper()
	m, _ := newTestModel(t, 10, 3)
	return m
}
