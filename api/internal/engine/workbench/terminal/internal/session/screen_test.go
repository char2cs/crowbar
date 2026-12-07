package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScreen_live(t *testing.T) {
	tests := []struct {
		name   string
		screen Screen
		want   bool
	}{
		{name: "empty", screen: Screen{}, want: false},
		{name: "with a model", screen: screenOf(&fakeModel{}), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.screen.live())
		})
	}
}
