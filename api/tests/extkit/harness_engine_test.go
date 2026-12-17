package extkit_test

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestEngineStop(t *testing.T) {
	home, err := extkit.NewHome(shortDir(t), homeEnvName)
	require.NoError(t, err)
	binary := fakeConfig(t).Binary
	engine, err := extkit.Start(context.Background(), binary, home)
	require.NoError(t, err)
	require.Equal(t, -1, engine.ExitCode())
	require.NoError(t, engine.Stop(context.Background()))
	<-engine.Exited()
	require.Equal(t, 0, engine.ExitCode())
}

func TestStartRefusesMissingBinary(t *testing.T) {
	home, err := extkit.NewHome(shortDir(t), homeEnvName)
	require.NoError(t, err)
	_, err = extkit.Start(context.Background(), "/nonexistent/crowbar", home)
	require.Error(t, err)
}

const launcherEnv = "EXTKIT_LAUNCH_ENGINE"

func TestLaunchEngine(t *testing.T) {
	dir := os.Getenv(launcherEnv)
	if dir == "" {
		return
	}
	home, err := extkit.NewHome(dir, homeEnvName)
	require.NoError(t, err)
	engine, err := extkit.Start(context.Background(), fakeConfig(t).Binary, home)
	require.NoError(t, err)
	_, err = fmt.Fprintln(os.Stdout, engine.Address())
	require.NoError(t, err)
	select {}
}

func TestEngineDiesWithItsStarter(t *testing.T) {
	self, err := os.Executable()
	require.NoError(t, err)
	launcher := exec.CommandContext(t.Context(), self, "-test.run=^TestLaunchEngine$")
	launcher.Env = append(os.Environ(), launcherEnv+"="+shortDir(t))
	stdout, err := launcher.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, launcher.Start())
	address, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err)
	socket := strings.TrimPrefix(strings.TrimSpace(address), "unix://")

	require.NoError(t, launcher.Process.Kill())
	_ = launcher.Wait()

	ctx, cancel := context.WithTimeout(t.Context(), testWindow)
	defer cancel()
	require.NoError(t, extkit.AwaitReleased(ctx, socket))
}
