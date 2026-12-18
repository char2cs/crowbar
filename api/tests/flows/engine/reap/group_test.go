package reap_test

import (
	"context"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/await"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"

	"github.com/stretchr/testify/require"
)

func TestGroupMembersAndKill(t *testing.T) {
	cmd := exec.CommandContext(context.Background(), "sleep", "600")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	require.NoError(t, cmd.Start())
	pgid := cmd.Process.Pid
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	t.Cleanup(func() { _ = reap.KillGroup(pgid) })

	members, err := reap.GroupMembers(context.Background(), pgid)
	require.NoError(t, err)
	require.Len(t, members, 1)
	require.Equal(t, pgid, members[0].PID)
	require.Contains(t, members[0].Command, "sleep 600")

	require.NoError(t, reap.KillGroup(pgid))
	<-exited
	members, err = reap.GroupMembers(context.Background(), pgid)
	require.NoError(t, err)
	require.Empty(t, members)
	require.NoError(t, reap.KillGroup(pgid))
}

func TestGroupMembersSkipsUnreapedZombies(t *testing.T) {
	cmd := exec.CommandContext(context.Background(), "sleep", "600")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	require.NoError(t, cmd.Start())
	pgid := cmd.Process.Pid
	t.Cleanup(func() {
		_ = reap.KillGroup(pgid)
		_ = cmd.Wait()
	})
	members, err := reap.GroupMembers(context.Background(), pgid)
	require.NoError(t, err)
	require.NoError(t, reap.KillGroup(pgid))

	require.NoError(t, await.AwaitExit(time.Minute, members))

	members, err = reap.GroupMembers(context.Background(), pgid)
	require.NoError(t, err)
	require.Empty(t, members)
}
