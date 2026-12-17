package internal

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWallClock_TellsRealTime(t *testing.T) {
	before := time.Now()

	now := wallClock{}.Now()

	assert.False(t, now.Before(before))
	assert.WithinDuration(t, time.Now(), now, time.Minute)
}

func TestWallClock_AfterAndAfterFuncFire(t *testing.T) {
	fired := make(chan struct{})

	timer := wallClock{}.AfterFunc(time.Millisecond, func() { close(fired) })
	defer timer.Stop()

	<-fired
	<-wallClock{}.After(time.Millisecond)
}

func TestIDGenerator_MintsDistinctIDs(t *testing.T) {
	first, second := idGenerator{}.New(), idGenerator{}.New()

	assert.NotEmpty(t, first)
	assert.NotEqual(t, first, second)
}

func TestOSPaths(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
	tests := map[string]struct {
		path string
		want bool
	}{
		"existing file": {file, true},
		"missing path":  {filepath.Join(dir, "none"), false},
		"existing dir":  {dir, true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := osPaths{}.Exists(tc.path)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
	info, err := osPaths{}.Stat(file)
	require.NoError(t, err)
	assert.Equal(t, int64(1), info.Size())
}

func TestWallClock_ThreadCPUReadsTheCallingThread(t *testing.T) {
	cpu, err := wallClock{}.ThreadCPU()
	require.NoError(t, err)

	used, err := cpu.Used()
	require.NoError(t, err)
	assert.GreaterOrEqual(t, used, time.Duration(0))
}
