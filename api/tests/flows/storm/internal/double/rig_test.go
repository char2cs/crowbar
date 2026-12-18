package double_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/rig"
)

type skipRecorder struct {
	double.Reporter
	skipped bool
}

func (s *skipRecorder) Helper() {}

func (s *skipRecorder) Skipf(
	string,
	...any,
) {
	s.skipped = true
	runtime.Goexit()
}

func TestWorkdirIsCreatedAndRemovedWithTheTest(t *testing.T) {
	var dir string
	t.Run("owner", func(t *testing.T) {
		dir = double.Workdir(t)
		require.DirExists(t, dir)
	})
	require.NoDirExists(t, dir)
}

func TestSpaceDirCopiesTheFixtureSpace(t *testing.T) {
	dir, err := double.SpaceDir(t)
	require.NoError(t, err)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.NotEmpty(t, entries)
	again, err := double.NewDirIn(t)()
	require.NoError(t, err)
	require.NotEqual(t, dir, again)
}

func TestRigConfigPointsAtTheProviderScript(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   string
	}{
		{"no script", "", ""},
		{"named script", "claude-ask.yaml", filepath.Join(double.ProviderScripts(), "claude-ask.yaml")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			config := double.RigConfig(t, tc.script)
			require.Equal(t, tc.want, config.Provider)
		})
	}
}

func TestStartRigSkipsWhenNoBinaryIsConfigured(t *testing.T) {
	t.Setenv("CROWBAR_FLOWS_BIN", "")
	recorder := &skipRecorder{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		double.StartRig(recorder, rig.Config{})
	}()
	<-done
	require.True(t, recorder.skipped)
}

func TestStartRigBootsAnEngineAndEnvOverBindsIt(t *testing.T) {
	started := double.StartRig(t, double.RigConfig(t, ""))
	env := double.EnvOver(t, started)
	require.Equal(t, started.Home(), env.Home)
	dir, err := env.NewDir()
	require.NoError(t, err)
	require.DirExists(t, dir)
}
