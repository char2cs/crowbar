package session

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
		s := newBareSession(realRenderer{}, "ph-idle", "/bin/sh", "/tmp", "")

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
