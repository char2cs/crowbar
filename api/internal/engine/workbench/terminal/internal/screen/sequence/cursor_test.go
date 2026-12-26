package sequence

import (
	"testing"

	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
)

func TestCursorStyleCode(t *testing.T) {
	tests := []struct {
		name  string
		shape vt.CursorStyle
		blink bool
		want  int
	}{
		{name: "block blinking", shape: vt.CursorBlock, blink: true, want: 1},
		{name: "block steady", shape: vt.CursorBlock, blink: false, want: 2},
		{name: "underline blinking", shape: vt.CursorUnderline, blink: true, want: 3},
		{name: "underline steady", shape: vt.CursorUnderline, blink: false, want: 4},
		{name: "bar blinking", shape: vt.CursorBar, blink: true, want: 5},
		{name: "bar steady", shape: vt.CursorBar, blink: false, want: 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sh := &decmode.State{CursorShape: tt.shape, CursorBlink: tt.blink}
			assert.Equal(t, tt.want, CursorStyleCode(sh))
		})
	}
}
