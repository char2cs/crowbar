package engine_test

import (
	"context"
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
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
	t.Cleanup(func() { _ = engine.KillGroup(pgid) })

	members, err := engine.GroupMembers(context.Background(), pgid)
	require.NoError(t, err)
	require.Len(t, members, 1)
	require.Equal(t, pgid, members[0].PID)
	require.Contains(t, members[0].Command, "sleep 600")

	require.NoError(t, engine.KillGroup(pgid))
	<-exited
	members, err = engine.GroupMembers(context.Background(), pgid)
	require.NoError(t, err)
	require.Empty(t, members)
	require.NoError(t, engine.KillGroup(pgid))
}

func TestGroupMembersSkipsUnreapedZombies(t *testing.T) {
	cmd := exec.CommandContext(context.Background(), "sleep", "600")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	require.NoError(t, cmd.Start())
	pgid := cmd.Process.Pid
	t.Cleanup(func() {
		_ = engine.KillGroup(pgid)
		_ = cmd.Wait()
	})
	members, err := engine.GroupMembers(context.Background(), pgid)
	require.NoError(t, err)
	require.NoError(t, engine.KillGroup(pgid))

	require.NoError(t, engine.AwaitExit(context.Background(), members))

	members, err = engine.GroupMembers(context.Background(), pgid)
	require.NoError(t, err)
	require.Empty(t, members)
}
