package runproc_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runproc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func helperEnv(
	mode string,
	payload string,
) []string {
	return append(os.Environ(), helperMode+"="+mode, helperPayload+"="+payload)
}

func helperRunner(
	t *testing.T,
	mode string,
	payload string,
	options runproc.RunnerOptions,
) *runproc.Runner {
	t.Helper()
	options.Executable = os.Args[0]
	if options.Cwd == "" {
		options.Cwd = t.TempDir()
	}
	if options.MaxStdout == 0 {
		options.MaxStdout = budgetLimit
	}
	if options.MaxStderr == 0 {
		options.MaxStderr = budgetLimit
	}
	options.Env = helperEnv(mode, payload)
	return runproc.NewRunner(options)
}

func TestRunner_Run_Output(t *testing.T) {
	dir := t.TempDir()
	resolved, err := filepath.EvalSymlinks(dir)
	require.NoError(t, err)
	tests := []struct {
		name    string
		mode    string
		payload string
		options runproc.RunnerOptions
		want    string
	}{
		{name: "stdout", mode: "stdout", payload: "hello world", want: "hello world"},
		{name: "requested directory", mode: "pwd", options: runproc.RunnerOptions{Cwd: dir}, want: resolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := helperRunner(t, tc.mode, tc.payload, tc.options).Run(context.Background(), nil)

			require.NoError(t, err)
			assert.Equal(t, tc.want, string(out))
		})
	}
}

func TestRunner_Run_Failures(t *testing.T) {
	tests := []struct {
		name    string
		mode    string
		payload string
		options runproc.RunnerOptions
		is      error
	}{
		{name: "stdout beyond the ceiling", mode: "flood", payload: "64", options: runproc.RunnerOptions{MaxStdout: 4096}, is: runproc.ErrOutputLimit},
		{name: "stderr beyond the ceiling", mode: "stderr", payload: strings.Repeat("e", 4096), options: runproc.RunnerOptions{MaxStderr: 16}, is: runproc.ErrOutputLimit},
		{name: "non-zero exit", mode: "exit", payload: "3", is: runproc.ErrCommandFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := helperRunner(t, tc.mode, tc.payload, tc.options).Run(context.Background(), nil)

			assert.ErrorIs(t, err, tc.is)
		})
	}
}

func TestRunner_Run_MissingExecutableIsUnavailable(t *testing.T) {
	runner := runproc.NewRunner(runproc.RunnerOptions{
		Executable: filepath.Join(t.TempDir(), "definitely-not-here"),
		MaxStdout:  budgetLimit,
		MaxStderr:  budgetLimit,
	})

	_, err := runner.Run(context.Background(), nil)

	assert.ErrorIs(t, err, runproc.ErrCommandUnavailable)
}

func TestRunner_Run_NonZeroExitCarriesTheCodeAndNeverLeaksThePath(t *testing.T) {
	_, err := helperRunner(t, "exit", "3", runproc.RunnerOptions{}).Run(context.Background(), nil)

	var exitErr *runproc.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 3, exitErr.Code)
	assert.NotContains(t, err.Error(), os.Args[0])
}

func TestRunner_Run_ACancelledContextIsReportedAsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := helperRunner(t, "block", "", runproc.RunnerOptions{}).Run(ctx, nil)

	assert.ErrorIs(t, err, context.Canceled)
}

func TestRunner_Run_APassedDeadlineIsReportedAsExceeded(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()

	_, err := helperRunner(t, "block", "", runproc.RunnerOptions{}).Run(ctx, nil)

	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

type permits struct {
	released int
	refuse   error
}

func (p *permits) acquire(
	_ context.Context,
) (
	release func(),
	err error,
) {
	if p.refuse != nil {
		return nil, p.refuse
	}
	return func() { p.released++ }, nil
}

func TestRunner_Run_AcquireIsHeldForTheCommandAndAlwaysReleased(t *testing.T) {
	tests := []struct {
		name         string
		mode         string
		payload      string
		wantReleased int
		wantErr      bool
	}{
		{name: "success", mode: "stdout", payload: "ok", wantReleased: 1},
		{name: "failed command", mode: "exit", payload: "1", wantReleased: 1, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			held := &permits{}
			runner := helperRunner(t, tc.mode, tc.payload, runproc.RunnerOptions{Acquire: held.acquire})

			_, err := runner.Run(context.Background(), nil)

			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, tc.wantReleased, held.released)
		})
	}
}

func TestRunner_Run_AcquireRefusalRunsNoCommand(t *testing.T) {
	sentinel := errors.New("budget exhausted")
	held := &permits{refuse: sentinel}

	_, err := helperRunner(t, "exit", "9", runproc.RunnerOptions{Acquire: held.acquire}).Run(context.Background(), nil)

	require.ErrorIs(t, err, sentinel)
	assert.Zero(t, held.released)
}

var (
	_ discovery.ModelExecutor = (*probeexec.ProbeExecutor)(nil)
	_ discovery.SlashExecutor = (*probeexec.ProbeExecutor)(nil)
)
