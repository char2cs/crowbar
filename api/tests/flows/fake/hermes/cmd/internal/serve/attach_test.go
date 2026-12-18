package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/cmd/internal/environment"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/cmd/internal/gateway"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "gateway" {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
		defer stop()
		os.Exit(Run(ctx, environment.Environment{Args: os.Args[1:], Lookup: os.LookupEnv, Stdout: os.Stdout, Exit: os.Exit, Executable: os.Args[0], Parent: os.Getppid()}))
	}
	os.Exit(m.Run())
}

func TestRunAttachLaunchesOneGatewayAndReusesIt(t *testing.T) {
	home := t.TempDir()
	script := flowskit.ScriptFile(t, textScript)
	t.Setenv("CROWBAR_FAKE_SCRIPT", script)
	env := func(out *bytes.Buffer) environment.Environment {
		return environment.Environment{
			Args:       []string{"gateway", "attach", "--json", "--recover"},
			Lookup:     flowskit.Environ(map[string]string{"CROWBAR_FAKE_SCRIPT": script, "HOME": home}).Lookup,
			Stdout:     out,
			Exit:       func(int) {},
			Executable: os.Args[0],
		}
	}
	var first, second bytes.Buffer
	require.Equal(t, 0, Run(context.Background(), env(&first)))
	var state gateway.State
	data, err := os.ReadFile(filepath.Join(home, stateFileName))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &state))
	t.Cleanup(func() { require.NoError(t, syscall.Kill(state.PID, syscall.SIGKILL)) })
	require.Equal(t, 0, Run(context.Background(), env(&second)))
	require.Equal(t, urlOf(t, first.Bytes()), urlOf(t, second.Bytes()))
	require.Contains(t, urlOf(t, first.Bytes()), "ws://127.0.0.1:")
}

func TestRunAttachRefusesAnUnrunnableGateway(t *testing.T) {
	got := Run(context.Background(), environment.Environment{
		Args:       []string{"gateway", "attach"},
		Lookup:     flowskit.Environ(map[string]string{"HOME": t.TempDir()}).Lookup,
		Stdout:     &bytes.Buffer{},
		Exit:       func(int) {},
		Executable: "/nonexistent/hermes",
	})
	require.Equal(t, 2, got)
}

func TestRunAttachLaunchesAGatewayThatDiesWithItsParent(t *testing.T) {
	parent := exec.CommandContext(context.Background(), "sleep", "600")
	require.NoError(t, parent.Start())
	t.Cleanup(func() { _ = parent.Process.Kill() })
	home := t.TempDir()
	script := flowskit.ScriptFile(t, textScript)
	t.Setenv("CROWBAR_FAKE_SCRIPT", script)
	var out bytes.Buffer
	got := Run(context.Background(), environment.Environment{
		Args:       []string{"gateway", "attach"},
		Lookup:     flowskit.Environ(map[string]string{"CROWBAR_FAKE_SCRIPT": script, "HOME": home}).Lookup,
		Stdout:     &out,
		Exit:       func(int) {},
		Executable: os.Args[0],
		Parent:     parent.Process.Pid,
	})
	require.Equal(t, 0, got)
	var state gateway.State
	data, err := os.ReadFile(filepath.Join(home, stateFileName))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &state))
	t.Cleanup(func() { _ = syscall.Kill(state.PID, syscall.SIGKILL) })
	address := strings.TrimPrefix(urlOf(t, out.Bytes()), "ws://")
	reachable := func() bool {
		conn, dialErr := (&net.Dialer{}).DialContext(context.Background(), "tcp", address)
		if dialErr != nil {
			return false
		}
		return conn.Close() == nil
	}
	require.True(t, reachable())

	require.NoError(t, parent.Process.Kill())
	_ = parent.Wait()
	require.Eventually(t, func() bool {
		return !reachable()
	}, 10*time.Second, 10*time.Millisecond)
}

func TestRunAttachLaunchesAGatewayThatInheritsNoExtraDescriptors(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("descriptor table is read from /proc")
	}
	leaked, err := os.Open(os.Args[0])
	require.NoError(t, err)
	t.Cleanup(func() { _ = leaked.Close() })
	parent := exec.CommandContext(context.Background(), "sleep", "600")
	require.NoError(t, parent.Start())
	t.Cleanup(func() { _ = parent.Process.Kill() })
	home := t.TempDir()
	script := flowskit.ScriptFile(t, textScript)
	t.Setenv("CROWBAR_FAKE_SCRIPT", script)
	got := Run(context.Background(), environment.Environment{
		Args:       []string{"gateway", "attach"},
		Lookup:     flowskit.Environ(map[string]string{"CROWBAR_FAKE_SCRIPT": script, "HOME": home}).Lookup,
		Stdout:     &bytes.Buffer{},
		Exit:       func(int) {},
		Executable: os.Args[0],
		Parent:     parent.Process.Pid,
	})
	require.Equal(t, 0, got)
	var state gateway.State
	data, err := os.ReadFile(filepath.Join(home, stateFileName))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &state))
	t.Cleanup(func() { _ = syscall.Kill(state.PID, syscall.SIGKILL) })
	entries, err := os.ReadDir("/proc/" + strconv.Itoa(state.PID) + "/fd")
	require.NoError(t, err)
	for _, entry := range entries {
		target, linkErr := os.Readlink("/proc/" + strconv.Itoa(state.PID) + "/fd/" + entry.Name())
		require.NoError(t, linkErr)
		require.NotEqual(t, os.Args[0], target)
	}
}
