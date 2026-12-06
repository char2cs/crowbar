package log_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCursorIsKeyedBySubscriberAndSource(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	require.NoError(t, l.Advance(ctx, "git", "space", 5))
	require.NoError(t, l.Advance(ctx, "git", "agent", 2))
	require.NoError(t, l.Advance(ctx, "app", "space", 9))

	tests := []struct {
		name       string
		subscriber string
		source     string
		want       int64
	}{
		{name: "git space", subscriber: "git", source: "space", want: 5},
		{name: "git agent", subscriber: "git", source: "agent", want: 2},
		{name: "app space", subscriber: "app", source: "space", want: 9},
		{name: "unknown", subscriber: "other", source: "space", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := l.Cursor(ctx, tt.subscriber, tt.source)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestAdvanceNeverMovesBackwards(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	require.NoError(t, l.Advance(ctx, "git", "space", 5))
	require.NoError(t, l.Advance(ctx, "git", "space", 3))

	got, err := l.Cursor(ctx, "git", "space")
	require.NoError(t, err)
	require.Equal(t, int64(5), got)
}
