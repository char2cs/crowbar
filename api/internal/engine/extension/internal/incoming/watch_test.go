package incoming_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
)

const changeDeadline = 10 * time.Second

func TestIncomingWatchSignalsAQueuedFile(t *testing.T) {
	home := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), changeDeadline)
	defer cancel()
	changes, err := incoming.New(home, quiet()).Watching.Watch(ctx)
	require.NoError(t, err)

	queued(t, home, "a.crowbar-ext")

	select {
	case <-changes:
	case <-ctx.Done():
		t.Fatal("no change signalled")
	}
}

func TestIncomingWatchClosesWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	changes, err := incoming.New(t.TempDir(), quiet()).Watching.Watch(ctx)
	require.NoError(t, err)

	cancel()

	require.True(t, drained(changes))
}

func drained(
	changes <-chan struct{},
) bool {
	deadline := time.After(changeDeadline)
	for {
		ended, expired := next(changes, deadline)
		if ended || expired {
			return ended
		}
	}
}

func next(
	changes <-chan struct{},
	deadline <-chan time.Time,
) (
	ended bool,
	expired bool,
) {
	select {
	case _, open := <-changes:
		return !open, false
	case <-deadline:
		return false, true
	}
}

func TestIncomingWatchFailsWhereTheDirectoryCannotExist(t *testing.T) {
	home := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(home, []byte("x"), 0o600))

	_, err := incoming.New(home, quiet()).Watching.Watch(t.Context())

	require.Error(t, err)
}
