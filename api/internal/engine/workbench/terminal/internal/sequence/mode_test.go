package sequence

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/shadow"
)

func TestSerializedModeOrder(t *testing.T) {
	tests := []struct {
		name string
		want []int
	}{
		{
			name: "cursor keys, mouse modes, focus, then bracketed paste",
			want: []int{
				shadow.DecModeCursorKeys,
				shadow.DecModeMouseNormal,
				shadow.DecModeMouseButton,
				shadow.DecModeMouseAny,
				shadow.DecModeMouseSGR,
				shadow.DecModeMouseURXVT,
				shadow.DecModeFocusEvents,
				shadow.DecModeBracketedPaste,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, SerializedModeOrder()) })
	}
}
