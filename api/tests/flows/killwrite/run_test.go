package killwrite_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
)

const fakeServeFailed = 6

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		if err := fakedaemon.Serve(os.Getenv(script.EnvScript)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(fakeServeFailed)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestKillWrite_SurvivesAKillAtEveryCommit(t *testing.T) {
	if os.Getenv(killwrite.EnvGate) == "" {
		t.Skipf("%s is set by the merge gate, which builds crowbar with testhooks", killwrite.EnvGate)
	}
	config, err := killwrite.ConfigFromEnv(os.Getenv)
	require.NoError(t, err)
	for _, point := range killwrite.Points(config) {
		t.Run(point.Name, func(t *testing.T) {
			require.NoError(t, killwrite.Run(t.Context(), config, socketDir(t), point))
		})
	}
	t.Run(killwrite.PointBootMigration, func(t *testing.T) {
		require.NoError(t, killwrite.RunBootMigration(t.Context(), config, socketDir(t)))
	})
}

func TestRunBootMigration_SurvivesAKillAtEveryStep(t *testing.T) {
	t.Parallel()
	require.NoError(t, killwrite.RunBootMigration(t.Context(), fakeConfig(t), t.TempDir()))
}

func TestRunBootMigration_FlagsAKillThatLosesAStep(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, killwrite.RunBootMigration(t.Context(), fakeConfig(t, fakedaemon.FlagTorn), t.TempDir()), killwrite.ErrDiverged)
}

func TestRun_KillsEveryCommitOfEveryPoint(t *testing.T) {
	for _, point := range killwrite.Points(fakeConfig(t)) {
		t.Run(point.Name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, runPoint(t, point.Name))
		})
	}
}

func TestRun_FlagsAHookThatMissedACommit(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, killwrite.PointDeleteSpace, fakedaemon.FlagTwice, fakedaemon.FlagSkipFirst), killwrite.ErrMissedKill)
}

func fakeConfig(
	t *testing.T,
	flags ...string,
) killwrite.Config {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	return killwrite.Config{
		Binary:          engine.Binary{Path: exe},
		BranchOutScript: strings.Join(append([]string{fakedaemon.ScriptName}, flags...), fakedaemon.ScriptSplit),
		Subject:         extkit.RerunSubject{ID: "ext", Version: "1", Package: "ext@1"},
		Update:          extkit.RerunSubject{ID: "ext", Version: "2", Package: "ext@2"},
		Migrate:         extkit.RerunSubject{ID: "ext", Version: "3", Package: "ext@3"},
	}
}

func socketDir(
	t *testing.T,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "kw")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	return dir
}

func runPoint(
	t *testing.T,
	name string,
	flags ...string,
) error {
	t.Helper()
	config := fakeConfig(t, flags...)
	for _, point := range killwrite.Points(config) {
		if point.Name == name {
			return killwrite.Run(t.Context(), config, t.TempDir(), point)
		}
	}
	require.Failf(t, "no such point", "%q", name)
	return nil
}
