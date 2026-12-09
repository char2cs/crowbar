package engine_test

import (
	"context"
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func sleeperWith(
	t *testing.T,
	env []string,
) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "sleep", "600")
	cmd.Env = env
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	return cmd
}

func TestKillTaggedKillsOnlyTheTaggedProcesses(t *testing.T) {
	tag := engine.NewReapTag()
	tagged := sleeperWith(t, []string{engine.EnvReapTag + "=" + tag, "PATH=/usr/bin:/bin"})
	other := sleeperWith(t, []string{engine.EnvReapTag + "=" + engine.NewReapTag(), "PATH=/usr/bin:/bin"})
	plain := sleeperWith(t, []string{"PATH=/usr/bin:/bin"})

	require.NoError(t, engine.KillTagged(context.Background(), tag))

	require.Error(t, tagged.Wait())
	require.NoError(t, syscall.Kill(other.Process.Pid, 0))
	require.NoError(t, syscall.Kill(plain.Process.Pid, 0))
}

func TestNewReapTagIsUnique(t *testing.T) {
	tags := map[string]bool{}
	for range 8 {
		tags[engine.NewReapTag()] = true
	}
	require.Len(t, tags, 8)
}
