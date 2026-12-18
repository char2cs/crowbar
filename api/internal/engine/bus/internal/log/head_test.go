package log_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/page"

	"github.com/stretchr/testify/require"
)

func TestReadResyncHeadSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bus.db")
	first := newLogAt(t, path, nil)
	ctx := context.Background()
	for seq := int64(1); seq <= 5; seq++ {
		created := epoch()
		if seq > 3 {
			created = epoch().Add(29 * 24 * time.Hour)
		}
		require.NoError(t, first.Append(ctx, fact(sourceFolder, seq, "folder.created", created)))
	}
	require.NoError(t, first.Retain(ctx, epoch().Add(30*24*time.Hour)))

	reopened := newLogAt(t, path, []string{"space-a"})
	batch, err := reopened.Read(ctx, page.Query{Source: sourceFolder, After: 0, Limit: pageLimit})
	require.NoError(t, err)
	require.Equal(t, []page.Marker{{Source: sourceFolder, Space: "space-a"}}, batch.Resync)
	require.Equal(t, int64(5), batch.Next)
}

func TestReadBehindCountRetentionResyncs(t *testing.T) {
	l := newLog(t, []string{"space-a"})
	ctx := context.Background()
	const total = 10005
	for seq := int64(1); seq <= total; seq++ {
		require.NoError(t, l.Append(ctx, fact(sourceFolder, seq, "folder.created", epoch())))
	}
	require.NoError(t, l.Retain(ctx, epoch()))

	batch, err := l.Read(ctx, page.Query{Source: sourceFolder, After: 0, Limit: pageLimit})
	require.NoError(t, err)
	require.Empty(t, batch.Facts)
	require.Len(t, batch.Resync, 1)
	require.Equal(t, int64(total), batch.Next)
}

type headCase struct {
	name   string
	source string
	seqs   []int64
	want   int64
}

func runHeadCase(
	t *testing.T,
	tt headCase,
) {
	t.Helper()
	l := newLog(t, nil)
	ctx := context.Background()
	for _, seq := range tt.seqs {
		require.NoError(t, l.Append(ctx, fact(tt.source, seq, "folder.created", epoch())))
	}
	require.NoError(t, l.Append(ctx, fact(otherSource(tt.source), 9, "folder.created", epoch())))

	got, err := l.Head(ctx, tt.source)

	require.NoError(t, err)
	require.Equal(t, tt.want, got)
}

func otherSource(
	source string,
) string {
	if source == sourceFolder {
		return sourceThread
	}
	return sourceFolder
}

func TestHead(t *testing.T) {
	tests := []headCase{
		{"empty source", sourceFolder, nil, 0},
		{"last appended seq", sourceFolder, []int64{1, 2, 7}, 7},
		{"other sources are ignored", sourceThread, []int64{3}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runHeadCase(t, tt) })
	}
}

func TestHeadReadsThroughRetention(t *testing.T) {
	l := newLog(t, nil)
	ctx := context.Background()
	for seq := int64(1); seq <= 10005; seq++ {
		require.NoError(t, l.Append(ctx, fact(sourceFolder, seq, "folder.created", epoch())))
	}
	require.NoError(t, l.Retain(ctx, epoch()))

	got, err := l.Head(ctx, sourceFolder)

	require.NoError(t, err)
	require.Equal(t, int64(10005), got)
}
