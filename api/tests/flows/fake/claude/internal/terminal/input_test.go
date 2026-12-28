package terminal

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func drain(
	input *Input,
) (
	got []string,
) {
	for line, ok := input.Next(context.Background()); ok; line, ok = input.Next(context.Background()) {
		got = append(got, line)
	}
	return got
}

func TestInputNext(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{name: "lines trimmed", source: " one \ntwo\n", want: []string{"one", "two"}},
		{name: "empty", source: "", want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, drain(NewInput(strings.NewReader(tc.source))))
		})
	}
}

func TestInputNextStopsWhenCancelled(t *testing.T) {
	reader, writer := io.Pipe()
	t.Cleanup(func() { require.NoError(t, writer.Close()) })
	input := NewInput(reader)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	line, ok := input.Next(ctx)
	require.False(t, ok)
	require.Empty(t, line)
}

func TestInputDrainFoldsEveryLineAlreadyTyped(t *testing.T) {
	input := NewInput(strings.NewReader("a\n b \nc\n"))
	first, open := input.Next(t.Context())
	require.True(t, open)
	require.Equal(t, "a", first)
	var queued string
	require.Eventually(t, func() bool {
		queued += input.Drain()
		return queued == "bc"
	}, time.Second, time.Millisecond)
	require.Empty(t, input.Drain())
}

func TestInputNextIfLeavesWhatIsNotWantedForNext(t *testing.T) {
	input := NewInput(strings.NewReader("one\ntwo\n"))
	first, open := input.Next(t.Context())
	require.True(t, open)
	require.Equal(t, "one", first)
	require.Eventually(t, input.Waiting, time.Second, time.Millisecond)

	_, ok := input.NextIf(func(string) bool { return false })
	require.False(t, ok)
	require.True(t, input.Waiting())
	kept, open := input.Next(t.Context())
	require.True(t, open)
	require.Equal(t, "two", kept)
}
