package pathlock_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/pathlock"
)

const deadline = 10 * time.Second

func TestTable_SamePathWaitsItsTurn(
	t *testing.T,
) {
	table := pathlock.New()
	unlock := table.Lock("/a")
	entered := make(chan struct{})
	go func() {
		defer close(entered)
		table.Lock("/a")()
	}()
	require.Eventually(t, func() bool { return table.Users("/a") == 2 }, deadline, time.Millisecond)
	select {
	case <-entered:
		require.Fail(t, "a held path was entered twice")
	default:
	}

	unlock()

	select {
	case <-entered:
	case <-time.After(deadline):
		require.Fail(t, "the waiter was never let in")
	}
	assert.Zero(t, table.Size())
}

func TestTable_SpellingsOfOneNameShareALock(
	t *testing.T,
) {
	table := pathlock.New()
	unlock := table.Lock("/dir/File.md")
	entered := make(chan struct{})
	go func() {
		defer close(entered)
		table.Lock("/dir/file.md")()
	}()
	require.Eventually(t, func() bool { return table.Users("/dir/FILE.md") == 2 }, deadline, time.Millisecond)

	unlock()

	select {
	case <-entered:
	case <-time.After(deadline):
		require.Fail(t, "the waiter was never let in")
	}
	assert.Zero(t, table.Size())
}

func TestTable_DifferentPathsDoNotWait(
	t *testing.T,
) {
	table := pathlock.New()
	first := table.Lock("/a")
	second := table.Lock("/b")
	assert.Equal(t, 2, table.Size())

	second()
	first()

	assert.Zero(t, table.Size())
}
