package log_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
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
	batch, err := reopened.Read(ctx, log.Query{Source: sourceFolder, After: 0, Limit: pageLimit})
	require.NoError(t, err)
	require.Equal(t, []log.Marker{{Source: sourceFolder, Space: "space-a"}}, batch.Resync)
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

	batch, err := l.Read(ctx, log.Query{Source: sourceFolder, After: 0, Limit: pageLimit})
	require.NoError(t, err)
	require.Empty(t, batch.Facts)
	require.Len(t, batch.Resync, 1)
	require.Equal(t, int64(total), batch.Next)
}
