package palette

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNotifySequence(t *testing.T) {
	tests := []struct {
		name string
		mode Mode
		want string
	}{
		{name: "dark", mode: Dark, want: "\x1b[?997;1n"},
		{name: "light", mode: Light, want: "\x1b[?997;2n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, string(NotifySequence(tt.mode))) })
	}
}
