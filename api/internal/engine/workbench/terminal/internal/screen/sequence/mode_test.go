package sequence

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
)

func TestSerializedModeOrder(t *testing.T) {
	tests := []struct {
		name string
		want []int
	}{
		{
			name: "cursor keys, mouse modes, focus, then bracketed paste",
			want: []int{
				decmode.DecModeCursorKeys,
				decmode.DecModeMouseNormal,
				decmode.DecModeMouseButton,
				decmode.DecModeMouseAny,
				decmode.DecModeMouseSGR,
				decmode.DecModeMouseURXVT,
				decmode.DecModeFocusEvents,
				decmode.DecModeBracketedPaste,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, SerializedModeOrder()) })
	}
}
