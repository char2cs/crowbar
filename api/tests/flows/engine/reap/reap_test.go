package reap_test

import (
	"context"
	"os"
	"os/exec"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	os.Exit(testkit.BlockedMain(m))
}

func sleeperWith(
	t *testing.T,
	env []string,
) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), os.Args[0])
	cmd.Env = append(env, testkit.BlockedEnv()...)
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
	require.Equal(t, []reap.Member{{PID: tagged.Process.Pid, Command: os.Args[0]}}, members)
}
