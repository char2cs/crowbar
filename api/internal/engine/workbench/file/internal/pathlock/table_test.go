package pathlock_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/pathlock"
)

const deadline = 10 * time.Second

func queue(
	ctx context.Context,
	lock func(context.Context, ...string) (func(), error),
	paths ...string,
) (
	granted <-chan func(),
	failed <-chan error,
) {
	releases := make(chan func(), 1)
	errs := make(chan error, 1)
	go func() {
		release, err := lock(ctx, paths...)
		if err != nil {
			errs <- err
			return
		}
		releases <- release
	}()
	granted, failed = releases, errs
	return granted, failed
}

func receive[T any](
	t *testing.T,
	from <-chan T,
) (
	got T,
) {
	t.Helper()
	select {
	case got = <-from:
	case <-time.After(deadline):
		require.FailNow(t, "nothing arrived")
	}
	return got
}

func TestTable_WaitersAreServedInTurnAndNothingIsKept(
	t *testing.T,
) {
	table := pathlock.New()
	first, err := table.File(context.Background(), "/r/dir/f")
	require.NoError(t, err)
	change, _ := queue(context.Background(), table.Tree, "/r/dir", "/r/probe")
	require.Eventually(t, func() bool { return isTaken(table.File, "/r/probe") }, deadline, time.Millisecond)
	save, _ := queue(context.Background(), table.File, "/r/dir/g")

	assert.Empty(t, change)
	assert.Empty(t, save)
	first()
	done := receive(t, change)
	assert.Empty(t, save)
	done()
	receive(t, save)()

	assert.False(t, isTaken(table.Tree, "/"))
}

func TestTable_ACancelledWaiterLeavesTheQueue(
	t *testing.T,
) {
	table := pathlock.New()
	held, err := table.File(context.Background(), "/r/f")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	_, failed := queue(ctx, table.File, "/r/f", "/r/probe")
	require.Eventually(t, func() bool { return isTaken(table.File, "/r/probe") }, deadline, time.Millisecond)

	cancel()

	require.ErrorIs(t, receive(t, failed), context.Canceled)
	assert.False(t, isTaken(table.File, "/r/probe"))
	held()
	assert.False(t, isTaken(table.Tree, "/"))
}
