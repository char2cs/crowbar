package main

import (
	"context"
	"io"
	"strings"
	"testing"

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
