package termscreen_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"

	"github.com/stretchr/testify/assert"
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
			line, refused := spawnplan.RefusedResume(shipped(t, "claude"), 1, tc.screen)

			assert.True(t, refused)
			assert.Equal(t, tc.want, line)
		})
	}
}

func shipped(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}
