package session

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func doneWhenDrained(
	s *Session,
	ch <-chan OutputFrame,
) (closedAfter <-chan bool) {
	result := make(chan bool, 1)
	go func() {
		drainUntilClosed(ch)
		result <- isDone(s)
	}()
	return result
}

func drainUntilClosed(ch <-chan OutputFrame) {
	for range ch {
	}
}

func isDone(s *Session) bool {
	select {
	case <-s.Done():
		return true
	default:
		return false
	}
}

func awaitNotify(
	t *testing.T,
	s *Session,
	what string,
) {
	t.Helper()
	select {
	case <-s.pumpNotify:
	case <-s.Done():
		t.Fatalf("the session exited before %s", what)
	}
}

func paintedState(
	t *testing.T,
	s *Session,
	marker string,
) ScreenState {
	t.Helper()
	for {
		st, ok := s.ScreenState()
		require.True(t, ok)
		if strings.Contains(st.Text, marker) {
			return st
		}
		awaitNotify(t, s, "painting "+marker)
	}
}

func TestNew(t *testing.T) {
	t.Run("exposes its id and starts with no exit code", func(t *testing.T) {
		s, err := New(realRenderer{}, "my-id", "/bin/sh", t.TempDir(), "profile-1", os.Environ(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		assert.Equal(t, "my-id", s.ID())
		assert.Equal(t, "/bin/sh", s.Shell())
		assert.Equal(t, "profile-1", s.ProfileID())
		assert.Equal(t, -1, s.ExitCode())
		assert.False(t, s.IsCommand())
	})

	t.Run("fails for a shell that does not exist", func(t *testing.T) {
		s, err := New(realRenderer{}, "sid-bad", "/nonexistent/shell/binary", t.TempDir(), "", os.Environ(), 80, 24, 0)

		require.Error(t, err)
		assert.Nil(t, s)
	})

	t.Run("a closed client channel implies Done is closed", func(t *testing.T) {
		s, err := newTestSession(t, "sid-close-order", t.TempDir())
		require.NoError(t, err)
		ch, err := s.Attach()
		require.NoError(t, err)
		closedAfter := doneWhenDrained(s, ch)

		require.NoError(t, s.Write([]byte("exit\n")))

		assert.True(t, <-closedAfter)
	})

	t.Run("accounts a positive model footprint while live", func(t *testing.T) {
		s, err := newTestSession(t, "sid-cap", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		assert.Positive(t, s.ModelBytes())
	})
}

func TestSession_NaturalExit(t *testing.T) {
	tests := []struct {
		name string
		line string
		want int
	}{
		{name: "clean exit", line: "exit 0\n", want: 0},
		{name: "failing exit", line: "exit 7\n", want: 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := newTestSession(t, "sid-exit", t.TempDir())
			require.NoError(t, err)

			require.NoError(t, s.Write([]byte(tt.line)))
			<-s.Done()

			require.NotNil(t, s.cmd.ProcessState, "natural shell exit must reap the child via cmd.Wait()")
			assert.True(t, s.cmd.ProcessState.Exited())
			assert.Equal(t, tt.want, s.ExitCode())
		})
	}
}

func TestNewRestored(t *testing.T) {
	t.Run("rebuilds the screen from a prior blob", func(t *testing.T) {
		dir := t.TempDir()
		src, err := newTestSession(t, "sid-src", dir)
		require.NoError(t, err)
		waitPrompt(t, src)
		runShell(t, src, "echo restoremarker")
		blob, _ := src.Snapshot()
		src.Kill()
		require.True(t, containsBytes(blob, "restoremarker"))
		require.True(t, containsBytes(blob, "CRWB1 "))

		s, err := NewRestored(realRenderer{}, "sid-restored", "/bin/sh", dir, "profX", testEnv(), blob)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)

		f, ok := waitFrame(t, ch)
		require.True(t, ok, "restored session must deliver a serialized attach frame")
		assert.True(t, containsBytes(f.Data, "restoremarker"), "got %q", f.Data)
	})

	t.Run("returns no session when the shell cannot start", func(t *testing.T) {
		blob := []byte("CRWB1 80 24 0 10000\nprior screen")

		s, err := NewRestored(realRenderer{}, "sid-restore-bad", "/nonexistent/shell/binary", t.TempDir(), "", os.Environ(), blob)

		assert.Nil(t, s)
		assert.Error(t, err)
	})
}

func TestNewCommand(t *testing.T) {
	t.Run("runs the argv and reports it as a command", func(t *testing.T) {
		argv := []string{"/bin/sh", "-c", "printf CMDMARKER; sleep 9999"}
		s, err := NewCommand(realRenderer{}, "cmd-id", argv, t.TempDir(), os.Environ(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)

		collectUntil(t, ch, "CMDMARKER")

		assert.Equal(t, "cmd-id", s.ID())
		assert.True(t, s.IsCommand())
		assert.Equal(t, strings.Join(argv, " "), s.Shell())
	})

	t.Run("keeps the bracketed paste its app sets at startup", func(t *testing.T) {
		argv := []string{"/bin/sh", "-c", `printf '\033[?2004hPASTEREADY'; sleep 9999`}
		s, err := NewCommand(realRenderer{}, "cmd-paste", argv, t.TempDir(), os.Environ(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		st := paintedState(t, s, "PASTEREADY")

		assert.True(t, st.BracketedPaste)
	})

	t.Run("refuses an empty argv", func(t *testing.T) {
		s, err := NewCommand(realRenderer{}, "x", nil, t.TempDir(), os.Environ(), 80, 24, 0)

		require.ErrorIs(t, err, ErrEmptyCommand)
		assert.Nil(t, s)
	})
}

func TestMain(m *testing.M) {
	testutil.RunWithoutLeaks(m)
}
