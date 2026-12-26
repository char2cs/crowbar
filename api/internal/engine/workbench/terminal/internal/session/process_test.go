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

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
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
		require.NoError(t, s.Write([]byte("perl -MPOSIX -e 'POSIX::setsid(); exec qw(sh -c), q(echo HOLDER-$$; exec sleep 9999)' &\n")))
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
		s, err := New(newRealRenderer(), "sid-terminate-graceful", "/bin/cat", t.TempDir(), "", testEnv(), 80, 24, 0)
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
	ch <-chan frame.Output,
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
		s, err := NewCommand(newRealRenderer(), "cmd-suspend-guard", argv, t.TempDir(), os.Environ(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		assert.False(t, s.IdleSuspendable())
		assert.False(t, s.ForceSuspendable())
	})
}

func TestShutdownDeliversThrottledOutput(t *testing.T) {
	argv := []string{"/bin/sh", "-c", "read go; printf first; printf last-bytes"}
	for range 20 {
		s, err := NewCommand(newRealRenderer(), "cmd-tail", argv, t.TempDir(), os.Environ(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)

		require.NoError(t, s.Write([]byte("\n")))

		var seen strings.Builder
		for out := range ch {
			seen.Write(out.Data)
		}

		assert.Contains(t, seen.String(), "last-bytes")
	}
}

type resetRecorder struct {
	fakeModel
	resets int
}

func (m *resetRecorder) OnForegroundReset() {
	m.resets++
}

func TestCheckForegroundResetLocked(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name       string
		foreground func(*os.File) (int, error)
		group      func(int) (int, error)
		lastPgid   int
		wantResets int
		wantLast   int
	}{
		{name: "foreground ioctl error skips the reset", foreground: fixedForeground(0, boom), group: fixedGroup(7, nil), lastPgid: 3, wantResets: 0, wantLast: 3},
		{name: "getpgid error skips the reset", foreground: fixedForeground(4242, nil), group: fixedGroup(0, boom), lastPgid: 3, wantResets: 0, wantLast: 3},
		{name: "the shell regaining the terminal resets once", foreground: fixedForeground(7, nil), group: fixedGroup(7, nil), lastPgid: 3, wantResets: 1, wantLast: 7},
		{name: "the shell staying foreground does not reset", foreground: fixedForeground(7, nil), group: fixedGroup(7, nil), lastPgid: 7, wantResets: 0, wantLast: 7},
		{name: "a child taking the terminal does not reset", foreground: fixedForeground(9, nil), group: fixedGroup(7, nil), lastPgid: 7, wantResets: 0, wantLast: 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &resetRecorder{}
			s := foregroundSession(t)
			s.model = screenOf(rec)
			s.foregroundPgid, s.pgidOf = tt.foreground, tt.group
			s.lastForegroundPgid = tt.lastPgid

			s.mu.Lock()
			s.checkForegroundResetLocked()
			s.mu.Unlock()

			assert.Equal(t, tt.wantResets, rec.resets)
			assert.Equal(t, tt.wantLast, s.lastForegroundPgid)
		})
	}
}

func TestCheckForegroundResetLocked_NoProcess(t *testing.T) {
	rec := &resetRecorder{}
	s := newFakeBareSession(t, "sid-fg-none", screenOf(rec))

	s.mu.Lock()
	s.checkForegroundResetLocked()
	s.mu.Unlock()

	assert.Zero(t, rec.resets)
}

func TestLatchForeground(t *testing.T) {
	tests := []struct {
		name  string
		group func(int) (int, error)
		want  int
	}{
		{name: "records the shell's group", group: fixedGroup(55, nil), want: 55},
		{name: "a failed lookup keeps the previous value", group: fixedGroup(0, errors.New("boom")), want: 11},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := foregroundSession(t)
			s.lastForegroundPgid = 11
			s.pgidOf = tt.group

			s.latchForeground()

			assert.Equal(t, tt.want, s.lastForegroundPgid)
		})
	}
}

func foregroundSession(t *testing.T) (s *Session) {
	t.Helper()
	s = newFakeBareSession(t, "sid-fg", screenOf(&fakeModel{cols: 80, rows: 24}))
	s.ptmx = closedFile(t)
	s.cmd = &exec.Cmd{Process: &os.Process{Pid: os.Getpid()}}
	return s
}

func TestIsIdleLocked(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name       string
		foreground func(*os.File) (int, error)
		group      func(int) (int, error)
		want       bool
	}{
		{name: "foreground ioctl error", foreground: fixedForeground(0, boom), group: fixedGroup(1, nil), want: false},
		{name: "getpgid error", foreground: fixedForeground(4242, nil), group: fixedGroup(0, boom), want: false},
		{name: "shell owns the terminal", foreground: fixedForeground(4242, nil), group: fixedGroup(4242, nil), want: true},
		{name: "a child owns the terminal", foreground: fixedForeground(9, nil), group: fixedGroup(4242, nil), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := foregroundSession(t)
			s.foregroundPgid, s.pgidOf = tt.foreground, tt.group

			assert.Equal(t, tt.want, s.IsIdle())
		})
	}
}

func TestIsIdle(t *testing.T) {
	t.Run("a session with no live pty is not idle", func(t *testing.T) {
		s := newBareSession(newRealRenderer(), "ph-idle", "/bin/sh", "/tmp", "")

		assert.False(t, s.IsIdle())
	})

	t.Run("a real shell is idle at its prompt and busy with a foreground child", func(t *testing.T) {
		s, err := newTestSession(t, "sid-idle", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		waitPrompt(t, s)
		assert.True(t, s.IsIdle())

		startForeground(t, s)
		assert.False(t, s.IsIdle())
	})
}
