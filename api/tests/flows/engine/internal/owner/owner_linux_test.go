package owner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
)

const starterEnv = "FLOWS_OWNER_HELPER"

func TestMain(m *testing.M) {
	if os.Getenv(starterEnv) != "" {
		startOwned()
	}
	os.Exit(testkit.BlockedMain(m))
}

func startOwned() {
	owned := exec.CommandContext(context.Background(), os.Args[0])
	owned.Env = append(append(os.Environ(), testkit.BlockedEnv()...), starterEnv+"=")
	owned.SysProcAttr = Group()
	if err := owned.Start(); err != nil {
		os.Exit(1)
	}
	fmt.Println(owned.Process.Pid)
	testkit.Block()
}

func processGone(
	pid int,
) bool {
	state, err := exec.CommandContext(context.Background(), "/bin/ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err != nil || strings.HasPrefix(string(state), "Z")
}

func TestGroupTiesTheEngineToItsOwner(t *testing.T) {
	attr := Group()

	require.True(t, attr.Setpgid)
	require.Equal(t, syscall.SIGTERM, attr.Pdeathsig)
}

func TestEngineExitsWhenTheTestProcessDies(t *testing.T) {
	starter := exec.CommandContext(t.Context(), os.Args[0])
	starter.Env = append(os.Environ(), starterEnv+"=1")
	stdout, err := starter.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, starter.Start())
	t.Cleanup(func() { _ = starter.Process.Kill() })
	var ownedPID int
	_, err = fmt.Fscanln(stdout, &ownedPID)
	require.NoError(t, err)
	t.Cleanup(func() { _ = syscall.Kill(-ownedPID, syscall.SIGKILL) })
	require.False(t, processGone(ownedPID))

	require.NoError(t, starter.Process.Kill())

	require.Eventually(t, func() bool { return processGone(ownedPID) }, 10*time.Second, 10*time.Millisecond)
}
