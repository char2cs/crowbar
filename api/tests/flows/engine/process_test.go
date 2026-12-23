package engine_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/engine"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/health"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"

	"github.com/stretchr/testify/require"
)

const (
	fakeModeEnv      = "FLOWS_FAKE_MODE"
	ownerHelperEnv   = "FLOWS_OWNER_HELPER"
	ownerBinaryEnv   = "FLOWS_OWNER_BINARY"
	fakeSocketEnv    = "FLOWS_FAKE_SOCKET"
	developMode      = "develop"
	developCrashMode = "develop-crash"
)

func TestMain(m *testing.M) {
	if os.Getenv(ownerHelperEnv) != "" {
		runOwnerHelper()
		syscall.Exit(0)
	}
	if mode := os.Getenv(fakeModeEnv); mode != "" {
		runFake(mode)
		syscall.Exit(0)
	}
	os.Exit(m.Run())
}

func runFake(mode string) {
	block := make(chan os.Signal, 1)
	signal.Notify(block, syscall.SIGTERM, syscall.SIGUSR2)
	if len(os.Args) > 1 && os.Args[1] == "paths" {
		runPaths(mode)
		return
	}
	switch mode {
	case developCrashMode:
		syscall.Exit(3)
	case "crash":
		fmt.Fprintln(os.Stderr, "boom")
		syscall.Exit(3)
	case "sleeper":
		signal.Reset(syscall.SIGTERM)
		<-block
		return
	case "silent":
		<-block
		return
	}
	body := `{"data":{"status":"ok"}}`
	if mode == "halted" {
		body = `{"data":{"status":"halted","detail":{"message":"ledger newer"}}}`
	}
	if mode == "deaf" {
		signal.Ignore(syscall.SIGTERM)
	}
	if mode == "orphan" {
		child := exec.CommandContext(context.Background(), os.Args[0])
		child.Env = []string{fakeModeEnv + "=sleeper"}
		if err := child.Start(); err != nil {
			syscall.Exit(4)
		}
	}
	if mode == "provider" {
		child := exec.CommandContext(context.Background(), os.Args[0])
		child.Args = []string{"claude"}
		child.Env = append(os.Environ(), fakeModeEnv+"=sleeper")
		if err := child.Start(); err != nil {
			syscall.Exit(4)
		}
	}
	if mode == "daemon" {
		child := exec.CommandContext(context.Background(), os.Args[0])
		child.Env = append(os.Environ(), fakeModeEnv+"=sleeper")
		child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := child.Start(); err != nil {
			syscall.Exit(4)
		}
		fmt.Printf("daemon=%d\n", child.Process.Pid)
	}
	dir, err := os.MkdirTemp("", "f")
	if err != nil {
		syscall.Exit(5)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	socket := filepath.Join(dir, "s")
	if mode == developMode {
		socket = os.Getenv(fakeSocketEnv)
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil {
		syscall.Exit(6)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v0/health", func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = w.Write([]byte(body))
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: time.Second}
	go func() { _ = server.Serve(listener) }()
	fmt.Println("starting")
	if mode != developMode {
		fmt.Printf("crowbar: ready address=unix://%s\n", socket)
	}
	for sig := range block {
		if sig == syscall.SIGTERM && mode != "deaf" {
			_ = server.Close()
			return
		}
	}
}

func runPaths(
	mode string,
) {
	switch mode {
	case "paths-fail":
		syscall.Exit(2)
	case "paths-garbage":
		fmt.Println("not json")
	case "paths-empty":
		fmt.Println(`{"socket":""}`)
	default:
		fmt.Printf("{\"socket\":%q}\n", os.Getenv(fakeSocketEnv))
	}
}

func startFake(
	t *testing.T,
	mode string,
	timeouts engine.Timeouts,
) (
	*engine.Process,
	sandbox.Home,
	error,
) {
	t.Helper()
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)
	exe, err := os.Executable()
	require.NoError(t, err)
	process, err := engine.Start(context.Background(), engine.Spec{
		Binary:   daemon.Binary{Path: exe},
		Home:     home,
		Env:      map[string]string{fakeModeEnv: mode},
		Version:  daemon.V0,
		Timeouts: timeouts,
	})
	return process, home, err
}

func quick() (
	timeouts engine.Timeouts,
) {
	timeouts = engine.DefaultTimeouts()
	timeouts.Poll = time.Millisecond
	return timeouts
}

func TestProcessLifecycle(t *testing.T) {
	process, home, err := startFake(t, "serve", quick())
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(process.Address(), "unix://"))
	require.NoError(t, process.WaitHealthy(context.Background()))

	pgid, err := syscall.Getpgid(process.PID())
	require.NoError(t, err)
	require.Equal(t, process.PID(), pgid)

	require.NoError(t, process.Stop(context.Background()))

	artifacts := stage.Artifacts{Dir: t.TempDir()}
	require.NoError(t, process.Preserve(artifacts))
	kept, err := os.ReadFile(filepath.Join(artifacts.Dir, "engine.log"))
	require.NoError(t, err)
	logged, err := os.ReadFile(home.LogPath())
	require.NoError(t, err)
	require.Equal(t, string(logged), string(kept))
	require.Contains(t, string(kept), "starting")
}

func TestProcessWaitHealthyFailsFastWhenDevelopBuildCrashes(t *testing.T) {
	process, err := startDevelopFake(t, developCrashMode, filepath.Join(t.TempDir(), "s"), quick())
	require.NoError(t, err)
	t.Cleanup(func() { _ = process.Stop(context.Background()) })

	err = process.WaitHealthy(context.Background())

	require.ErrorIs(t, err, engine.ErrExitedEarly)
}

func TestProcessStartFailures(t *testing.T) {
	short := quick()
	short.Ready = 100 * time.Millisecond
	tests := []struct {
		name    string
		mode    string
		timeout engine.Timeouts
		wantErr error
	}{
		{name: "crash before ready", mode: "crash", timeout: quick(), wantErr: engine.ErrExitedEarly},
		{name: "never ready", mode: "silent", timeout: short, wantErr: context.DeadlineExceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			process, _, err := startFake(t, tc.mode, tc.timeout)
			require.ErrorIs(t, err, tc.wantErr)
			require.Nil(t, process)
		})
	}
}

func TestProcessStartsInItsHomeUnlessToldOtherwise(t *testing.T) {
	outside := t.TempDir()
	tests := []struct {
		name string
		dir  string
		want func(home sandbox.Home) string
	}{
		{name: "no directory asked for", want: func(home sandbox.Home) string { return home.Root }},
		{name: "a directory asked for", dir: outside, want: func(sandbox.Home) string { return outside }},
	}
	binary := filepath.Join(t.TempDir(), "crowbar")
	body := "#!/bin/sh\n" + testkit.PathsBranch + "pwd -P > \"$HOME/cwd\"\nexit 3\n"
	require.NoError(t, os.WriteFile(binary, []byte(body), 0o700))
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			home, err := sandbox.NewHome(t.Context(), t.TempDir(), binary)
			require.NoError(t, err)

			_, err = engine.Start(t.Context(), engine.Spec{Binary: daemon.Binary{Path: binary}, Home: home, Dir: tc.dir, Timeouts: quick()})

			require.ErrorIs(t, err, engine.ErrExitedEarly)
			printed, err := os.ReadFile(filepath.Join(home.Root, "cwd"))
			require.NoError(t, err)
			want, err := filepath.EvalSymlinks(tc.want(home))
			require.NoError(t, err)
			require.Equal(t, want, strings.TrimSpace(string(printed)))
		})
	}
}

func TestProcessStartMissingBinary(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)
	_, err = engine.Start(context.Background(), engine.Spec{
		Binary:   daemon.Binary{Path: filepath.Join(t.TempDir(), "none")},
		Home:     home,
		Timeouts: quick(),
	})
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestProcessWaitHealthyHalted(t *testing.T) {
	process, _, err := startFake(t, "halted", quick())
	require.NoError(t, err)
	t.Cleanup(func() { _ = process.Stop(context.Background()) })

	err = process.WaitHealthy(context.Background())

	require.ErrorIs(t, err, health.ErrHalted)
	require.ErrorContains(t, err, "ledger newer")
}

func TestProcessStopReportsLeftovers(t *testing.T) {
	process, _, err := startFake(t, "orphan", quick())
	require.NoError(t, err)
	pgid := process.PID()
	t.Cleanup(func() { _ = reap.KillGroup(pgid) })

	err = process.Stop(context.Background())

	require.ErrorIs(t, err, reap.ErrLeftoverProcesses)
	members, listErr := reap.GroupMembers(context.Background(), pgid)
	require.NoError(t, listErr)
	require.Empty(t, members)
}

func TestProcessStopTimeout(t *testing.T) {
	timeouts := quick()
	timeouts.Stop = 100 * time.Millisecond
	process, home, err := startFake(t, "deaf", timeouts)
	require.NoError(t, err)
	pgid := process.PID()
	t.Cleanup(func() { _ = reap.KillGroup(pgid) })

	err = process.Stop(context.Background())

	require.NoError(t, err)
	logged, readErr := os.ReadFile(home.LogPath())
	require.NoError(t, readErr)
	require.Contains(t, string(logged), "harness: engine outlived SIGTERM for 100ms and was killed")
	members, listErr := reap.GroupMembers(context.Background(), pgid)
	require.NoError(t, listErr)
	require.Empty(t, members)
}

func daemonPID(
	t *testing.T,
	home sandbox.Home,
) int {
	t.Helper()
	logged, err := os.ReadFile(home.LogPath())
	require.NoError(t, err)
	_, tail, found := strings.Cut(string(logged), "daemon=")
	require.True(t, found)
	pid, err := strconv.Atoi(strings.Fields(tail)[0])
	require.NoError(t, err)
	return pid
}

func TestProcessStopReapsDaemonsOutsideItsGroup(t *testing.T) {
	tests := []struct {
		name   string
		strike strike
	}{
		{name: "after a normal stop", strike: noStrike},
		{name: "after the engine was killed with SIGKILL", strike: killEngine},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			process, pid := startDaemonFake(t)
			tc.strike(t, process)

			_ = process.Stop(context.Background())

			requireGone(t, pid)
		})
	}
}

type strike func(
	t *testing.T,
	process *engine.Process,
)

func noStrike(
	*testing.T,
	*engine.Process,
) {
}

func requireGone(
	t *testing.T,
	pid int,
) {
	t.Helper()
	require.Eventually(t, func() bool {
		return syscall.Kill(pid, 0) != nil
	}, 10*time.Second, 10*time.Millisecond)
}

func killEngine(
	t *testing.T,
	process *engine.Process,
) {
	t.Helper()
	require.NoError(t, syscall.Kill(process.PID(), syscall.SIGKILL))
}

func startDaemonFake(
	t *testing.T,
) (
	*engine.Process,
	int,
) {
	t.Helper()
	process, home, err := startFake(t, "daemon", quick())
	require.NoError(t, err)
	pid := daemonPID(t, home)
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	require.NoError(t, syscall.Kill(pid, 0))
	return process, pid
}

func runOwnerHelper() {
	home, err := sandbox.NewHome(context.Background(), os.Getenv(ownerHelperEnv), os.Getenv(ownerBinaryEnv))
	if err != nil {
		syscall.Exit(2)
	}
	exe, err := os.Executable()
	if err != nil {
		syscall.Exit(2)
	}
	process, err := engine.Start(context.Background(), engine.Spec{
		Binary:   daemon.Binary{Path: exe},
		Home:     home,
		Env:      map[string]string{fakeModeEnv: "serve"},
		Version:  daemon.V0,
		Timeouts: quick(),
	})
	if err != nil {
		syscall.Exit(3)
	}
	fmt.Println(process.PID())
	select {}
}

func TestProcessStopFailsWhenAProviderIsNotAFake(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)
	exe, err := os.Executable()
	require.NoError(t, err)
	process, err := engine.Start(context.Background(), engine.Spec{
		Binary:   daemon.Binary{Path: exe},
		Home:     home,
		Env:      map[string]string{fakeModeEnv: "provider"},
		Version:  daemon.V0,
		Timeouts: quick(),
		Fakes:    t.TempDir(),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = reap.KillGroup(process.PID()) })

	err = process.Stop(context.Background())

	require.ErrorIs(t, err, provider.ErrProviderEscaped)
}

func startDevelopFake(
	t *testing.T,
	mode string,
	socket string,
	timeouts engine.Timeouts,
) (
	*engine.Process,
	error,
) {
	t.Helper()
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)
	exe, err := os.Executable()
	require.NoError(t, err)
	return engine.Start(context.Background(), engine.Spec{
		Binary:   daemon.Binary{Path: exe, Readiness: daemon.ReadyHealth},
		Home:     home,
		Env:      map[string]string{fakeModeEnv: mode, fakeSocketEnv: socket},
		Version:  daemon.V0,
		Timeouts: timeouts,
	})
}

func TestDevelopAddress(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "s")
	tests := []struct {
		name    string
		mode    string
		wantErr string
	}{
		{name: "paths reports the socket", mode: developMode},
		{name: "paths exits non-zero", mode: "paths-fail", wantErr: "develop address"},
		{name: "paths prints invalid json", mode: "paths-garbage", wantErr: "develop address: decode"},
		{name: "paths reports an empty socket", mode: "paths-empty", wantErr: engine.ErrNoSocket.Error()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			process, err := startDevelopFake(t, tc.mode, socket, quick())
			requireDevelopStart(t, process, err, tc.wantErr, socket)
		})
	}
}

func requireDevelopStart(
	t *testing.T,
	process *engine.Process,
	err error,
	wantErr string,
	socket string,
) {
	t.Helper()
	if wantErr != "" {
		require.ErrorContains(t, err, wantErr)
		require.Nil(t, process)
		return
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = process.Stop(context.Background()) })
	require.Equal(t, "unix://"+socket, process.Address())
	require.NoError(t, process.WaitHealthy(context.Background()))
}

func processGone(
	pid int,
) bool {
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return true
	}
	_, afterName, _ := strings.Cut(string(stat), ") ")
	return strings.HasPrefix(afterName, "Z")
}

func TestEngineExitsWhenTheTestProcessDies(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	owner := exec.CommandContext(t.Context(), exe)
	owner.Env = append(os.Environ(), ownerHelperEnv+"="+t.TempDir(), ownerBinaryEnv+"="+testkit.PathsBinary(t))
	stdout, err := owner.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, owner.Start())
	t.Cleanup(func() { _ = owner.Process.Kill() })
	var enginePID int
	_, err = fmt.Fscanln(stdout, &enginePID)
	require.NoError(t, err)
	t.Cleanup(func() { _ = syscall.Kill(-enginePID, syscall.SIGKILL) })
	require.False(t, processGone(enginePID))

	require.NoError(t, owner.Process.Kill())

	require.Eventually(t, func() bool { return processGone(enginePID) }, 10*time.Second, 10*time.Millisecond)
}
