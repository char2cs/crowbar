package session

import (
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKill(t *testing.T) {
	t.Run("ends the session and closes Done", func(t *testing.T) {
		s, err := newTestSession(t, "sid-1", t.TempDir())
		require.NoError(t, err)

		s.Kill()

		<-s.Done()
		assert.Error(t, s.Write([]byte("hello")))
	})

	t.Run("a bare session shuts down without a process", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-kill-bare", 200)

		s.Kill()

		<-s.Done()
	})

	t.Run("is idempotent", func(t *testing.T) {
		s, err := newTestSession(t, "sid-kill-twice", t.TempDir())
		require.NoError(t, err)

		s.Kill()
		s.Kill()

		<-s.Done()
	})

	t.Run("returns while a detached process still holds the terminal", func(t *testing.T) {
		s, err := newTestSession(t, "sid-kill-holder", t.TempDir())
		require.NoError(t, err)
		ch, err := s.Attach()
		require.NoError(t, err)
		require.NoError(t, s.Write([]byte("setsid sh -c 'echo HOLDER-$$; exec sleep 9999' &\n")))
		holderRe := regexp.MustCompile(`HOLDER-([0-9]+)`)
		var seen string
		for holderRe.FindStringSubmatch(seen) == nil {
			seen += collectUntilAny(t, ch)
		}
		holder, err := strconv.Atoi(holderRe.FindStringSubmatch(seen)[1])
		require.NoError(t, err)
		t.Cleanup(func() { killHolder(t, holder) })

		killed := make(chan struct{})
		go func() {
			s.Kill()
			close(killed)
		}()

		select {
		case <-killed:
		case <-time.After(10 * time.Second):
			require.FailNow(t, "Kill blocked on a process that outlived the shell")
		}
	})

	t.Run("reaps a foreground job that ignores SIGHUP", func(t *testing.T) {
		s, err := newTestSession(t, "sid-kill-ignores-hup", t.TempDir())
		require.NoError(t, err)
		ch, err := s.Attach()
		require.NoError(t, err)
		require.NoError(t, s.Write([]byte("sh -c 'trap \"\" HUP; echo JOB-$$; exec sleep 9999'\n")))
		jobRe := regexp.MustCompile(`JOB-([0-9]+)`)
		var seen string
		for jobRe.FindStringSubmatch(seen) == nil {
			seen += collectUntilAny(t, ch)
		}
		job, err := strconv.Atoi(jobRe.FindStringSubmatch(seen)[1])
		require.NoError(t, err)
		t.Cleanup(func() { killHolder(t, job) })
		require.Eventually(t, func() bool { return !s.IsIdle() }, 5*time.Second, 10*time.Millisecond)

		s.Kill()

		require.Eventually(t, func() bool {
			return errors.Is(syscall.Kill(job, 0), syscall.ESRCH)
		}, 5*time.Second, 10*time.Millisecond, "Kill must reap the foreground job")
	})
}

func TestTerminate(t *testing.T) {
	t.Run("a graceful exit dies from SIGTERM", func(t *testing.T) {
		s, err := New(realRenderer{}, "sid-terminate-graceful", "/bin/cat", t.TempDir(), "", testEnv(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		s.Terminate(2 * time.Second)
		<-s.Done()

		require.NotNil(t, s.cmd.ProcessState, "graceful exit must still reap the child via cmd.Wait()")
		ws, ok := s.cmd.ProcessState.Sys().(syscall.WaitStatus)
		require.True(t, ok)
		require.True(t, ws.Signaled())
		assert.Equal(t, syscall.SIGTERM, ws.Signal())
	})

	t.Run("falls back to kill when the signal is ignored", func(t *testing.T) {
		s, err := newTestSession(t, "sid-terminate-fallback", t.TempDir())
		require.NoError(t, err)
		ch, err := s.Attach()
		require.NoError(t, err)
		require.NoError(t, s.Write([]byte("trap '' TERM; echo MARKER-$$\n")))
		markerRe := regexp.MustCompile(`MARKER-[0-9]+`)
		var seen string
		for !markerRe.MatchString(seen) {
			seen += collectUntilAny(t, ch)
		}

		const grace = 200 * time.Millisecond
		start := time.Now()
		s.Terminate(grace)
		elapsed := time.Since(start)
		<-s.Done()

		assert.GreaterOrEqual(t, elapsed, grace)
		require.NotNil(t, s.cmd.ProcessState)
		ws, ok := s.cmd.ProcessState.Sys().(syscall.WaitStatus)
		require.True(t, ok)
		require.True(t, ws.Signaled())
		assert.Equal(t, syscall.SIGKILL, ws.Signal())
	})

	t.Run("a session with no process acts like kill", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-terminate-placeholder", 200)

		s.Terminate(5 * time.Second)

		<-s.Done()
	})

	t.Run("a session whose pty is live but has no process is killed", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-terminate-noproc", 200)
		s.ptmx = closedFile(t)

		s.Terminate(5 * time.Second)

		<-s.Done()
	})
}

func killHolder(
	t *testing.T,
	pid int,
) {
	t.Helper()
	_ = syscall.Kill(pid, syscall.SIGKILL)
	require.Eventually(t, func() bool {
		return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
	}, 5*time.Second, 10*time.Millisecond, "the detached holder must exit")
}

func collectUntilAny(
	t *testing.T,
	ch <-chan OutputFrame,
) string {
	t.Helper()
	f, ok := <-ch
	require.True(t, ok, "channel closed before the trap was confirmed")
	return string(f.Data)
}

func TestSuspendable(t *testing.T) {
	t.Run("a detached forced shell is eligible but an attached one is not", func(t *testing.T) {
		s, err := newTestSession(t, "sid-bfs1", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		assert.True(t, s.ForceSuspendable())

		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)

		assert.False(t, s.ForceSuspendable())
		assert.False(t, s.IdleSuspendable())
	})

	t.Run("an idle detached shell is eligible", func(t *testing.T) {
		s, err := newTestSession(t, "shell-suspend-guard", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		waitIdlePrompt(t, s)

		assert.True(t, s.IdleSuspendable())
	})

	t.Run("a command is never eligible", func(t *testing.T) {
		argv := []string{"/bin/sh", "-c", "sleep 30"}
		s, err := NewCommand(realRenderer{}, "cmd-suspend-guard", argv, t.TempDir(), os.Environ(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		assert.False(t, s.IdleSuspendable())
		assert.False(t, s.ForceSuspendable())
	})
}

func TestReap(t *testing.T) {
	tests := []struct {
		name string
		cmd  func() *exec.Cmd
		want int
	}{
		{name: "no command", cmd: func() *exec.Cmd { return nil }, want: -1},
		{name: "clean exit", cmd: func() *exec.Cmd { return startedCommand(t, "exit 0") }, want: 0},
		{name: "failing exit", cmd: func() *exec.Cmd { return startedCommand(t, "exit 3") }, want: 3},
		{name: "never started", cmd: func() *exec.Cmd { return exec.CommandContext(t.Context(), "/bin/true") }, want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, reap(tt.cmd()))
		})
	}
}

func TestShutdownDeliversThrottledOutput(t *testing.T) {
	argv := []string{"/bin/sh", "-c", "read go; printf first; printf last-bytes"}
	for range 20 {
		s, err := NewCommand(realRenderer{}, "cmd-tail", argv, t.TempDir(), os.Environ(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)

		require.NoError(t, s.Write([]byte("\n")))

		var seen strings.Builder
		for frame := range ch {
			seen.Write(frame.Data)
		}

		assert.Contains(t, seen.String(), "last-bytes")
	}
}

func startedCommand(
	t *testing.T,
	script string,
) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "/bin/sh", "-c", script)
	require.NoError(t, cmd.Start())
	return cmd
}
