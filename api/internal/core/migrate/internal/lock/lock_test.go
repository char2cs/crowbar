package lock

import (
	"os"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestRegression_StateDirSingleInstanceLock(t *testing.T) {
	h := testutil.FixtureHome(t)

	first, err := Lock(h)
	require.NoError(t, err)

	_, err = Lock(h)
	require.ErrorIs(t, err, ErrHomeLocked)

	require.NoError(t, first.Close())
	third, err := Lock(h)
	require.NoError(t, err)
	require.NoError(t, third.Close())

	info, err := os.Stat(h.State())
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	if runtime.GOOS != "windows" {
		assert.Equal(t, os.FileMode(0o700), info.Mode().Perm(), "state/ is owner-only")
	}
}

func TestLockHome_CloseIsIdempotent(t *testing.T) {
	lock, err := Lock(testutil.FixtureHome(t))
	require.NoError(t, err)

	require.NoError(t, lock.Close())
	require.NoError(t, lock.Close())
}

func TestLockHome_FailsWhenStateIsAFile(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state", "not a directory")

	_, err := Lock(h)

	require.ErrorContains(t, err, "migrate:")
	require.NotErrorIs(t, err, ErrHomeLocked)
}

func TestProbeLock(t *testing.T) {
	h := testutil.FixtureHome(t)

	assert.False(t, Probe(h), "a home that was never opened has no holder")
	assert.NoDirExists(t, h.State())

	require.NoError(t, os.MkdirAll(h.State(), 0o750))
	before := testutil.TreeSnapshot(t, h)
	assert.False(t, Probe(h))
	assert.NoFileExists(t, h.LockFile())
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))

	lock, err := Lock(h)
	require.NoError(t, err)
	assert.True(t, Probe(h))

	require.NoError(t, lock.Close())
	assert.False(t, Probe(h))

	again, err := Lock(h)
	require.NoError(t, err, "probing must not leave the lock held")
	require.NoError(t, again.Close())
}
