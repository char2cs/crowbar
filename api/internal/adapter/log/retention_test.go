package log_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

const (
	sevenDays = 7 * 24 * time.Hour
	keepCount = 10000
)

func seed(
	t *testing.T,
	path string,
	count int,
) {
	t.Helper()
	err := openDB(t, path).Exec(
		`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < ?)
		INSERT INTO log_facts(source, seq, id, name, payload, created)
		SELECT 'space', i, 'e', 'thread.created', x'7b7d', ? FROM n`,
		count,
		epoch().UnixNano(),
	).Error
	require.NoError(t, err)
}

func TestRetainDropsFactsOlderThanSevenDays(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	now := epoch().Add(30 * 24 * time.Hour)
	require.NoError(t, l.Append(ctx, fact("space", 1, now.Add(-sevenDays-time.Second))))
	require.NoError(t, l.Append(ctx, fact("space", 2, now.Add(-sevenDays))))
	require.NoError(t, l.Append(ctx, fact("space", 3, now)))

	require.NoError(t, l.Retain(ctx, now))

	facts, err := l.ReadFrom(ctx, "space", 1, 10)
	require.NoError(t, err)
	require.Equal(t, []int64{2, 3}, seqs(facts))
	_, err = l.ReadFrom(ctx, "space", 0, 10)
	require.ErrorIs(t, err, journal.ErrBehindRetention)
}

func TestRetainKeepsTenThousandNewestPerSource(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "bus.db")
	l, err := buslog.New(openDB(t, path))
	require.NoError(t, err)
	const total = keepCount + 3
	seed(t, path, total)
	appendAll(t, l, "agent", []int64{1})

	require.NoError(t, l.Retain(ctx, epoch()))

	facts, err := l.ReadFrom(ctx, "space", 3, total)
	require.NoError(t, err)
	require.Len(t, facts, keepCount)
	require.Equal(t, int64(4), facts[0].Seq)
	_, err = l.ReadFrom(ctx, "space", 2, 1)
	require.ErrorIs(t, err, journal.ErrBehindRetention)
	other, err := l.ReadFrom(ctx, "agent", 0, 1)
	require.NoError(t, err)
	require.Equal(t, []int64{1}, seqs(other))
}

func TestRetainOnEmptyLogAndRepeat(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	require.NoError(t, l.Retain(ctx, epoch()))
	appendAll(t, l, "space", []int64{1})
	require.NoError(t, l.Retain(ctx, epoch()))
	require.NoError(t, l.Retain(ctx, epoch()))

	facts, err := l.ReadFrom(ctx, "space", 0, 10)
	require.NoError(t, err)
	require.Equal(t, []int64{1}, seqs(facts))
}

func TestRetainPrunesCursorsBehindTheFloor(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	now := epoch().Add(30 * 24 * time.Hour)
	require.NoError(t, l.Append(ctx, fact("space", 1, now.Add(-sevenDays-time.Second))))
	require.NoError(t, l.Append(ctx, fact("space", 2, now.Add(-sevenDays-time.Second))))
	require.NoError(t, l.Append(ctx, fact("space", 3, now)))
	require.NoError(t, l.Advance(ctx, "gone", "space", 1))
	require.NoError(t, l.Advance(ctx, "live", "space", 3))
	require.NoError(t, l.Advance(ctx, "gone", "agent", 4))

	require.NoError(t, l.Retain(ctx, now))

	tests := []struct {
		name       string
		subscriber string
		source     string
		want       int64
	}{
		{name: "behind the floor is dropped", subscriber: "gone", source: "space", want: 0},
		{name: "caught up is kept", subscriber: "live", source: "space", want: 3},
		{name: "source without a floor is kept", subscriber: "gone", source: "agent", want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := l.Cursor(ctx, tt.subscriber, tt.source)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
