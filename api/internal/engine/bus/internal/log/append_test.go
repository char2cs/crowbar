package log_test

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/page"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
)

func TestAppendStoresFactsAndPresence(t *testing.T) {
	tests := []struct {
		name  string
		names []string
	}{
		{name: "relayed facts", names: []string{"folder.created", "thread.changed"}},
		{name: "presence facts directly", names: []string{"space.opened", "thread.opened", "space.closed"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLog(t, nil)
			appendNames(t, l, sourceFolder, tc.names)
			batch, err := l.Read(context.Background(), page.Query{Source: sourceFolder, Limit: pageLimit})
			require.NoError(t, err)
			require.Equal(t, tc.names, namesOf(batch))
		})
	}
}

func TestAppendIsIdempotentPerSourceAndSeq(t *testing.T) {
	l := newLog(t, nil)
	for range 3 {
		require.NoError(t, l.Append(context.Background(), fact(sourceFolder, 1, "folder.created", epoch())))
	}
	batch, err := l.Read(context.Background(), page.Query{Source: sourceFolder, Limit: pageLimit})
	require.NoError(t, err)
	require.Len(t, batch.Facts, 1)
}

func TestAppendRefusesSignalsAndWrapsFailures(t *testing.T) {
	l := newLog(t, nil)
	err := l.Append(context.Background(), fact(sourceFolder, 1, "fs.changed", epoch()))
	require.Error(t, err)

	failed := log.New(failing{err: errBoom}, spaces{})
	err = failed.Append(context.Background(), fact(sourceFolder, 1, "folder.created", epoch()))
	require.ErrorIs(t, err, errBoom)
}

func TestAppendConcurrentWritersAreAllKept(t *testing.T) {
	l := newLog(t, nil)
	const writers = 8
	const perWriter = 25
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			appendSource(t, l, fmt.Sprintf("source-%d", w), perWriter)
		})
	}
	wg.Wait()
	for w := range writers {
		batch, err := l.Read(context.Background(), page.Query{Source: fmt.Sprintf("source-%d", w), Limit: pageLimit})
		require.NoError(t, err)
		require.Len(t, batch.Facts, perWriter)
	}
}

func TestAppendSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bus.db")
	first := openStore(t, path)
	written := log.New(first, spaces{})
	appendSource(t, written, sourceFolder, 3)

	second := openStore(t, path)
	reopened := log.New(second, spaces{})
	batch, err := reopened.Read(context.Background(), page.Query{Source: sourceFolder, After: 1, Limit: pageLimit})
	require.NoError(t, err)
	require.Len(t, batch.Facts, 2)
	require.Equal(t, int64(3), batch.Next)
}
