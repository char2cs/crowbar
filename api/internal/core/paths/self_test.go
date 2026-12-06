package paths

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelfExecutable(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	want, err := filepath.EvalSymlinks(exe)
	require.NoError(t, err)

	got, err := SelfExecutable()

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestLiveExecutable_FallsBackWhenTheBinaryIsGone(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "crowbar")
	want := gone
	if runtime.GOOS == "linux" {
		want = fmt.Sprintf("/proc/%d/exe", 4242)
	}

	got := liveExecutable(gone+deletedSuffix, 4242)

	assert.Equal(t, want, got)
}
