package session

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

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
