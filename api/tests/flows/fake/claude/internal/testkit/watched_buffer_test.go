package testkit_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"
)

func TestWatchedBufferWrite(t *testing.T) {
	tests := []struct {
		name     string
		writes   []string
		wantHeld bool
	}{
		{name: "plain text", writes: []string{"hello"}, wantHeld: false},
		{name: "notice in one write", writes: []string{testkit.HoldNotice}, wantHeld: true},
		{name: "notice split across writes", writes: []string{testkit.HoldNotice[:10], testkit.HoldNotice[10:]}, wantHeld: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buffer := testkit.NewWatchedBuffer()
			writeAll(t, buffer, tc.writes)
			require.Equal(t, strings.Join(tc.writes, ""), buffer.String())
			require.Equal(t, tc.wantHeld, isHeld(buffer))
		})
	}
}

func writeAll(
	t *testing.T,
	buffer *testkit.WatchedBuffer,
	writes []string,
) {
	t.Helper()
	for _, text := range writes {
		written, err := buffer.Write([]byte(text))
		require.NoError(t, err)
		require.Equal(t, len(text), written)
	}
}

func isHeld(
	buffer *testkit.WatchedBuffer,
) bool {
	select {
	case <-buffer.Held:
		return true
	default:
		return false
	}
}
