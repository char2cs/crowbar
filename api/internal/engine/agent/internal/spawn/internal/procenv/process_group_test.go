package procenv_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnlaunch"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLauncher_Launch_PutsTheChildAndItsDescendantsInOneProcessGroup(t *testing.T) {
	process, err := spawnlaunch.NewLauncher().Launch(context.Background(), []string{os.Args[0]}, helperEnv("fork", ""), t.TempDir())
	require.NoError(t, err)
	reader := bufio.NewReader(process.Stdout())

	var childPID, grandchildPID int
	_, err = fmt.Fscan(reader, &childPID, &grandchildPID)
	require.NoError(t, err)
	group, err := syscall.Getpgid(grandchildPID)

	require.NoError(t, err)
	assert.Equal(t, childPID, group)
	assert.NoError(t, process.Kill())
}

func helperEnv(
	mode string,
	payload string,
) []string {
	return append(os.Environ(), helperMode+"="+mode, helperPayload+"="+payload)
}

var (
	_ discovery.ModelExecutor = (*probeexec.ProbeExecutor)(nil)
	_ discovery.SlashExecutor = (*probeexec.ProbeExecutor)(nil)
)

const (
	helperMode    = "CROWBAR_SPAWN_HELPER"
	helperPayload = "HELPER_PAYLOAD"
	floodChunk    = 1024
	budgetLimit   = 1 << 20
)

func TestMain(m *testing.M) {
	mode := os.Getenv(helperMode)
	if mode == "" {
		os.Exit(m.Run())
	}
	os.Exit(runHelper(mode, os.Getenv(helperPayload)))
}

func runHelper(
	mode string,
	payload string,
) int {
	switch mode {
	case "stdout":
		_, _ = fmt.Fprint(os.Stdout, payload)
	case "stderr":
		_, _ = fmt.Fprint(os.Stderr, payload)
	case "flood":
		count, _ := strconv.Atoi(payload)
		for range count {
			_, _ = fmt.Fprint(os.Stdout, strings.Repeat("x", floodChunk))
		}
	case "exit":
		code, _ := strconv.Atoi(payload)
		return code
	case "block":
		select {}
	case "fork":
		return forkGrandchild()
	case "cat":
		_, _ = io.Copy(os.Stdout, os.Stdin)
	case "env":
		_, _ = fmt.Fprint(os.Stdout, os.Getenv(helperPayload))
	case "pwd":
		wd, _ := os.Getwd()
		resolved, err := filepath.EvalSymlinks(wd)
		if err == nil {
			wd = resolved
		}
		_, _ = fmt.Fprint(os.Stdout, wd)
	}
	return 0
}

func forkGrandchild() int {
	grandchild := osexec.CommandContext(context.Background(), os.Args[0])
	grandchild.Env = helperEnv("block", "")
	if err := grandchild.Start(); err != nil {
		return 1
	}
	_, _ = fmt.Fprintln(os.Stdout, os.Getpid(), grandchild.Process.Pid)
	select {}
}
