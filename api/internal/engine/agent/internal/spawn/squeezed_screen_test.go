package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestRefusedResume_ReadsTheScreenByteForByte(t *testing.T) {
	const refusal = "No conversation found with session ID: abc"
	tests := []struct {
		name   string
		screen string
		want   string
	}{
		{name: "multibyte prefix", screen: "❯ ✔ " + refusal, want: "❯ ✔ " + refusal},
		{name: "invalid utf-8 before the line", screen: "\xff\xfe" + refusal, want: "\xff\xfe" + refusal},
		{name: "extra spaces inside the needle are kept in the line", screen: "No   conversation found with session ID:  abc", want: "No conversation found with session ID:  abc"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			line, refused := spawn.RefusedResume(shipped(t, "claude"), 1, tc.screen)

			assert.True(t, refused)
			assert.Equal(t, tc.want, line)
		})
	}
}
