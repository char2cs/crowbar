package engine_test

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/engine"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/home"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/stretchr/testify/require"
)

func TestEngineStop(t *testing.T) {
	homeDir, err := home.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	binary := crowbar.Config(t).Binary
	daemon, err := engine.Start(context.Background(), binary, homeDir)
	require.NoError(t, err)
	require.Equal(t, -1, daemon.ExitCode())
	require.NoError(t, daemon.Stop(context.Background()))
	<-daemon.Exited()
	require.Equal(t, 0, daemon.ExitCode())
}

func TestStartRefusesMissingBinary(t *testing.T) {
	homeDir, err := home.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	_, err = engine.Start(context.Background(), "/nonexistent/crowbar", homeDir)
	require.Error(t, err)
}

const launcherEnv = "EXTKIT_LAUNCH_ENGINE"

func TestLaunchEngine(t *testing.T) {
	dir := os.Getenv(launcherEnv)
	if dir == "" {
		return
	}
	homeDir, err := home.NewHome(dir, crowbar.HomeEnvName)
	require.NoError(t, err)
	daemon, err := engine.Start(context.Background(), crowbar.Config(t).Binary, homeDir)
	require.NoError(t, err)
	_, err = fmt.Fprintln(os.Stdout, daemon.Address())
	require.NoError(t, err)
	select {}
}

func TestEngineDiesWithItsStarter(t *testing.T) {
	self, err := os.Executable()
	require.NoError(t, err)
	launcher := exec.CommandContext(t.Context(), self, "-test.run=^TestLaunchEngine$")
	launcher.Env = append(os.Environ(), launcherEnv+"="+crowbar.ShortDir(t))
	stdout, err := launcher.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, launcher.Start())
	address, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err)
	socket := strings.TrimPrefix(strings.TrimSpace(address), "unix://")

	require.NoError(t, launcher.Process.Kill())
	_ = launcher.Wait()

	ctx, cancel := context.WithTimeout(t.Context(), crowbar.TestWindow)
	defer cancel()
	require.NoError(t, session.AwaitReleased(ctx, socket))
}
