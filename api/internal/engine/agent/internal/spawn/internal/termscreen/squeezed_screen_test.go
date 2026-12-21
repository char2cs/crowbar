package termscreen_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/termscreen"

	"github.com/stretchr/testify/assert"
)

func TestSqueezedScreenFind_ReadsTheScreenByteForByte(t *testing.T) {
	const refusal = "No conversation found with session ID: abc"
	tests := []struct {
		name   string
		screen string
		want   string
	}{
		{name: "multibyte prefix", screen: "❯ ✔ " + refusal, want: "❯ ✔ " + refusal},
		{name: "invalid utf-8 before the line", screen: "\xff\xfe" + refusal, want: "\xff\xfe" + refusal},
		{name: "extra spaces inside the needle are kept in the line", screen: "No   conversation found with session ID:  abc", want: "No conversation found with session ID:  abc"},
		{name: "wrapped across rows", screen: "No conversation foun\nd with session ID: abc\n", want: refusal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			line, found := termscreen.SqueezeScreen(tc.screen).Find("No conversation found with session ID:")

			assert.True(t, found)
			assert.Equal(t, tc.want, line)
		})
	}
}

func TestSqueezedScreenFind_AnAbsentNeedleIsNotFound(t *testing.T) {
	_, found := termscreen.SqueezeScreen("Killed").Find("No conversation found")

	assert.False(t, found)
}
