package reap_test

import (
	"context"
	"os/exec"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"

	"github.com/stretchr/testify/require"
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
	tag := reap.NewReapTag()
	tagged := sleeperWith(t, []string{reap.EnvReapTag + "=" + tag, "PATH=/usr/bin:/bin"})
	other := sleeperWith(t, []string{reap.EnvReapTag + "=" + reap.NewReapTag(), "PATH=/usr/bin:/bin"})
	plain := sleeperWith(t, []string{"PATH=/usr/bin:/bin"})

	require.NoError(t, reap.KillTagged(context.Background(), tag))

	require.Error(t, tagged.Wait())
	require.NoError(t, syscall.Kill(other.Process.Pid, 0))
	require.NoError(t, syscall.Kill(plain.Process.Pid, 0))
}

func TestNewReapTagIsUnique(t *testing.T) {
	tags := map[string]bool{}
	for range 8 {
		tags[reap.NewReapTag()] = true
	}
	require.Len(t, tags, 8)
}

func TestTaggedListsOnlyTheTaggedProcesses(t *testing.T) {
	tag := reap.NewReapTag()
	tagged := sleeperWith(t, []string{reap.EnvReapTag + "=" + tag, "PATH=/usr/bin:/bin"})
	sleeperWith(t, []string{"PATH=/usr/bin:/bin"})

	members, err := reap.Tagged(context.Background(), tag)

	require.NoError(t, err)
	require.Equal(t, []reap.Member{{PID: tagged.Process.Pid, Command: "sleep"}}, members)
}
