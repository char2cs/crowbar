package alarm

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func piped(t *testing.T) (
	opened *kqueue,
	notice int,
) {
	t.Helper()
	ends := []int{0, 0}
	require.NoError(t, unix.Pipe(ends))
	t.Cleanup(func() { assert.NoError(t, unix.Close(ends[1])) })
	opened, err := openKqueue(ends[0], func() error { return unix.Close(ends[0]) })
	require.NoError(t, err)
	return opened, ends[1]
}

func TestKqueue_WaitReturnsForAPastMoment(t *testing.T) {
	kernel, _ := piped(t)
	defer func() { assert.NoError(t, kernel.Close()) }()

	require.NoError(t, kernel.Set(time.Now().Add(-time.Second)))

	require.NoError(t, kernel.Wait())
}

func TestKqueue_WaitReturnsWhenTheClockIsSet(t *testing.T) {
	kernel, notice := piped(t)
	defer func() { assert.NoError(t, kernel.Close()) }()
	require.NoError(t, kernel.Set(time.Now().Add(time.Hour)))

	_, err := unix.Write(notice, make([]byte, noticeSize))
	require.NoError(t, err)

	require.NoError(t, kernel.Wait())
}

func TestKqueue_CloseEndsTheWait(t *testing.T) {
	kernel, _ := piped(t)
	require.NoError(t, kernel.Set(time.Now().Add(time.Hour)))
	waited := make(chan error, 1)
	go func() { waited <- kernel.Wait() }()

	require.NoError(t, kernel.Close())

	require.ErrorIs(t, <-waited, os.ErrClosed)
}

func TestKqueue_WaitAfterCloseSaysItIsClosed(t *testing.T) {
	kernel, _ := piped(t)
	require.NoError(t, kernel.Close())

	require.ErrorIs(t, kernel.Wait(), os.ErrClosed)
}
