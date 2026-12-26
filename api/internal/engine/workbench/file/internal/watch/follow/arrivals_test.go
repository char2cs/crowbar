package follow_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/follow"
)

const arrivalDeadline = 10 * time.Second

func arrived(
	t *testing.T,
	signals <-chan struct{},
) (open bool) {
	t.Helper()
	select {
	case _, open = <-signals:
		return open
	case <-time.After(arrivalDeadline):
		t.Fatal("no signal")
		return false
	}
}

func TestArrivalsSignalsAFileRenamedIntoTheFolder(t *testing.T) {
	dir := t.TempDir()
	written := filepath.Join(t.TempDir(), "a.crowbar-ext")
	require.NoError(t, os.WriteFile(written, []byte("x"), 0o600))
	signals, err := follow.Arrivals(t.Context(), dir)
	require.NoError(t, err)

	require.NoError(t, os.Rename(written, filepath.Join(dir, "a.crowbar-ext")))

	require.True(t, arrived(t, signals))
}

func TestArrivalsClosesWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	signals, err := follow.Arrivals(ctx, t.TempDir())
	require.NoError(t, err)

	cancel()

	require.False(t, arrived(t, signals))
}
