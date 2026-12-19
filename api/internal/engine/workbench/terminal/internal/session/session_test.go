package session

import (
	"bytes"
	"image/color"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/spec"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doneWhenDrained(
	s *Session,
	ch <-chan frame.Output,
) (closedAfter <-chan bool) {
	result := make(chan bool, 1)
	go func() {
		drainUntilClosed(ch)
		result <- isDone(s)
	}()
	return result
}

func drainUntilClosed(ch <-chan frame.Output) {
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
) domain.TerminalScreenState {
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
		s, err := New(newRealRenderer(), "my-id", "/bin/sh", t.TempDir(), "profile-1", os.Environ(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		assert.Equal(t, "my-id", s.ID())
		assert.Equal(t, "/bin/sh", s.Shell())
		assert.Equal(t, "profile-1", s.ProfileID())
		assert.Equal(t, -1, s.ExitCode())
		assert.False(t, s.IsCommand())
	})

	t.Run("fails for a shell that does not exist", func(t *testing.T) {
		s, err := New(newRealRenderer(), "sid-bad", "/nonexistent/shell/binary", t.TempDir(), "", os.Environ(), 80, 24, 0)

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

		s, err := NewRestored(newRealRenderer(), "sid-restored", "/bin/sh", dir, "profX", testEnv(), blob)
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

		s, err := NewRestored(newRealRenderer(), "sid-restore-bad", "/nonexistent/shell/binary", t.TempDir(), "", os.Environ(), blob)

		assert.Nil(t, s)
		assert.Error(t, err)
	})
}

func TestNewCommand(t *testing.T) {
	t.Run("runs the argv and reports it as a command", func(t *testing.T) {
		argv := []string{"/bin/sh", "-c", "printf CMDMARKER; sleep 9999"}
		s, err := NewCommand(newRealRenderer(), "cmd-id", argv, t.TempDir(), os.Environ(), 80, 24, 0)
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
		s, err := NewCommand(newRealRenderer(), "cmd-paste", argv, t.TempDir(), os.Environ(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		st := paintedState(t, s, "PASTEREADY")

		assert.True(t, st.BracketedPaste)
	})

	t.Run("refuses an empty argv", func(t *testing.T) {
		s, err := NewCommand(newRealRenderer(), "x", nil, t.TempDir(), os.Environ(), 80, 24, 0)

		require.ErrorIs(t, err, ErrEmptyCommand)
		assert.Nil(t, s)
	})
}

func TestMain(m *testing.M) {
	testutil.RunWithoutLeaks(m)
}

func TestApplyBirthTheme(t *testing.T) {
	tests := []struct {
		name   string
		params spec.Params
		want   bool
	}{
		{name: "no theme is a no-op", params: spec.Params{}, want: false},
		{name: "theme reaches a theme-aware model", params: spec.Params{ThemeBg: color.Black, ThemeFg: color.White}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &themedFakeModel{}

			applyBirthTheme(screenOf(m), tt.params)

			assert.Equal(t, tt.want, m.applied)
		})
	}

	t.Run("a model that is not theme-aware is left alone", func(t *testing.T) {
		assert.NotPanics(t, func() {
			applyBirthTheme(screenOf(&fakeModel{}), spec.Params{ThemeBg: color.Black})
		})
	})

	t.Run("an empty screen is left alone", func(t *testing.T) {
		assert.NotPanics(t, func() {
			applyBirthTheme(screen.Screen{}, spec.Params{ThemeBg: color.Black})
		})
	})
}

type themedFakeModel struct {
	fakeModel
	applied bool
}

func (m *themedFakeModel) SetDefaultColors(
	bg color.Color,
	fg color.Color,
) {
	m.applied = true
}

func (m *themedFakeModel) ThemeNotifyEnabled() bool {
	return false
}

func TestSpawn(t *testing.T) {
	t.Run("a default create persists an 80x24 header with the default scrollback", func(t *testing.T) {
		s, err := New(newRealRenderer(), "sid-defsize", "/bin/sh", t.TempDir(), "", os.Environ(), 0, 0, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		blob, _ := s.Snapshot()

		assert.True(t, strings.HasPrefix(string(blob), "CRWB1 80 24 0 10000\n"), "got %q", firstLine(blob))
	})

	t.Run("a model-driven session emits synthesized ANSI", func(t *testing.T) {
		s, err := New(newRealRenderer(), "sid-md", "/bin/sh", t.TempDir(), "", testEnv(), 80, 24, 200)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)

		require.NoError(t, s.Write([]byte("echo MD-MARKER-42\n")))

		assert.Contains(t, collectUntil(t, ch, "MD-MARKER-42"), "\x1b[")
	})

	t.Run("a device status query is answered to the pty", func(t *testing.T) {
		bash, err := exec.LookPath("bash")
		require.NoError(t, err, "the CPR read vehicle needs bash")
		s, err := New(newRealRenderer(), "sid-md-cpr", bash, t.TempDir(), "", os.Environ(), 80, 24, 200)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)

		script := "printf '\\x1b[6n'; IFS= read -rs -t 3 -d R REPLY; " +
			"if [ -n \"$REPLY\" ]; then printf 'CPR'; printf -- '-ANSWERED\\n'; else printf 'NO'; printf 'ANSWER\\n'; fi\n"
		require.NoError(t, s.Write([]byte(script)))

		data := collectUntil(t, ch, "CPR-ANSWERED", "NOANSWER")
		assert.Contains(t, data, "CPR-ANSWERED")
		assert.NotContains(t, data, "NOANSWER")
	})

	t.Run("the pty master of a naturally exited session is closed", func(t *testing.T) {
		pinned := []*os.File{exitedSessionPTY(t, "sid-fd-warmup")}
		baseline := openFDs(t)

		for _, id := range []string{"sid-fd-1", "sid-fd-2", "sid-fd-3"} {
			pinned = append(pinned, exitedSessionPTY(t, id))
		}
		after := openFDs(t)
		runtime.KeepAlive(pinned)

		assert.Equal(t, baseline, after)
	})
}

func openFDs(t *testing.T) int {
	t.Helper()
	dir, err := os.Open("/dev/fd")
	require.NoError(t, err)
	names, err := dir.Readdirnames(-1)
	require.NoError(t, err)
	require.NoError(t, dir.Close())
	return len(names)
}

func exitedSessionPTY(
	t *testing.T,
	id string,
) *os.File {
	t.Helper()
	s, err := New(newRealRenderer(), id, "/bin/sh", t.TempDir(), "", os.Environ(), 80, 24, 0)
	require.NoError(t, err)

	s.mu.Lock()
	ptmx := s.ptmx
	s.mu.Unlock()
	require.NotNil(t, ptmx)

	require.NoError(t, s.Write([]byte("exit\n")))
	<-s.Done()
	return ptmx
}

func TestStartResponseSink(t *testing.T) {
	t.Run("a flood of device queries never wedges teardown", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-md-sink-deadlock", 200)
		pr, pw, err := os.Pipe()
		require.NoError(t, err)
		s.ptmx = pw
		t.Cleanup(func() { require.NoError(t, pr.Close()) })
		s.startResponseSink(s.ptmx)

		pumped := make(chan struct{})
		go func() {
			s.pumpStep(bytes.Repeat([]byte("\x1b[6n"), 12000))
			close(pumped)
		}()
		<-pumped

		killed := make(chan struct{})
		go func() {
			s.Kill()
			close(killed)
		}()
		<-killed
	})

	t.Run("the sink is installed on the model", func(t *testing.T) {
		m := &fakeModel{}
		s := newFakeBareSession(t, "sid-sink", screenOf(m))
		_, pw, err := os.Pipe()
		require.NoError(t, err)
		s.ptmx = pw
		t.Cleanup(s.Kill)

		s.startResponseSink(s.ptmx)

		assert.NotNil(t, m.sink)
	})
}
