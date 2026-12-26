package log_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/page"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
)

func TestRetainDropsAgedFactsOnly(t *testing.T) {
	tests := []struct {
		name     string
		now      time.Time
		wantKept int
	}{
		{name: "inside the window keeps everything", now: epoch().Add(24 * time.Hour), wantKept: 3},
		{name: "past the window drops everything aged", now: epoch().Add(8 * 24 * time.Hour), wantKept: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLog(t, nil)
			appendSource(t, l, sourceFolder, 3)
			require.NoError(t, l.Retain(context.Background(), tc.now))

			batch, err := l.Read(context.Background(), page.Query{Source: sourceFolder, After: 3, Limit: pageLimit})
			require.NoError(t, err)
			require.Empty(t, batch.Resync)

			kept, err := l.Read(context.Background(), page.Query{Source: sourceFolder, After: 0, Limit: pageLimit})
			require.NoError(t, err)
			require.Len(t, kept.Facts, tc.wantKept)
			require.Equal(t, int64(3), kept.Next)
		})
	}
}

func TestRetainWrapsFailure(t *testing.T) {
	l := log.New(failing{err: errBoom}, spaces{})
	require.ErrorIs(t, l.Retain(context.Background(), epoch()), errBoom)
}
