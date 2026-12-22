package escape_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/escape"
)

func TestStripper_Strip(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain text passes", input: "hello", want: "hello"},
		{name: "title sequence removed", input: "a\x1b]2;title\x07b", want: "ab"},
		{name: "icon sequence removed", input: "a\x1b]1;icon\x1b\\b", want: "ab"},
		{name: "other osc kept", input: "\x1b]8;;u\x07", want: "\x1b]8;;u\x07"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stripper escape.Stripper
			assert.Equal(t, tt.want, string(stripper.Strip([]byte(tt.input))))
		})
	}
}

func TestStripper_Reset(t *testing.T) {
	var stripper escape.Stripper
	stripper.Strip([]byte("\x1b]2;par"))
	stripper.Reset()
	assert.Equal(t, "x", string(stripper.Strip([]byte("x"))))
}
