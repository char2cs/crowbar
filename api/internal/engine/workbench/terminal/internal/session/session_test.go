package session

import (
	"bytes"
	"fmt"
	"image/color"
	"math/rand/v2"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/diff"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/serialize"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/spec"
	"github.com/char2cs/crowbar/api/internal/testutil/process"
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
) domainterminal.ScreenState {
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
	process.RunWithoutLeaks(m)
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

const shellPrompt = "<<CRWB-RDY>>"

func newRealRenderer() renderer.Renderer {
	return renderer.New()
}

func crash() {
	var items []int
	_ = items[len(items)]
}

type panicSwitches struct {
	resize    atomic.Bool
	serialize atomic.Bool
	write     atomic.Bool
}

type fakeModel struct {
	panics     *panicSwitches
	cols, rows int
	degraded   bool
	parsePanic int
	sink       func([]byte)
	closed     atomic.Bool
}

func (m *fakeModel) Write(p []byte) {
	if m.panics != nil && m.panics.write.Load() {
		crash()
	}
}

func (m *fakeModel) Resize(
	cols int,
	rows int,
) {
	if m.panics != nil && m.panics.resize.Load() {
		crash()
	}
	m.cols, m.rows = cols, rows
}

func (m *fakeModel) OnForegroundReset() {}

func (m *fakeModel) HeaderState() (
	cols int,
	rows int,
	alt bool,
	scrollbackLines int,
) {
	return m.cols, m.rows, false, 0
}

func (m *fakeModel) ModelBytes() int64 {
	return 0
}

func (m *fakeModel) Close() {
	m.closed.Store(true)
}

func (m *fakeModel) SetResponseSink(sink func([]byte)) {
	m.sink = sink
}

type fakeHealthyModel struct {
	fakeModel
}

func (m *fakeHealthyModel) Degraded() bool {
	return m.degraded
}

func (m *fakeHealthyModel) ParsePanics() int {
	return m.parsePanic
}

type fakeSerializer struct {
	panics *panicSwitches
	text   string
}

func (s fakeSerializer) Serialize(screen.Screen) []byte {
	if s.panics != nil && s.panics.serialize.Load() {
		crash()
	}
	return []byte(s.text)
}

func screenOf[M interface {
	screen.Input
	screen.Geometry
	screen.Resources
}](
	parts M,
) screen.Screen {
	return screen.Screen{Input: parts, Geometry: parts, Resources: parts}
}

type fixedRenderer struct {
	screen     screen.Screen
	serializer serialize.Encoder
}

func (r fixedRenderer) NewScreen(
	cols int,
	rows int,
	scrollbackLines int,
) (
	screen.Screen,
	serialize.Encoder,
) {
	return r.screen, r.serializer
}

func (fixedRenderer) NewEmitter() diff.Emitter {
	return fakeEmitter{}
}

func (fixedRenderer) GridBytes(
	cols int,
	rows int,
) int64 {
	return 0
}

type recordingRenderer struct {
	built []*fakeModel
}

func (r *recordingRenderer) NewScreen(
	cols int,
	rows int,
	scrollbackLines int,
) (
	screen.Screen,
	serialize.Encoder,
) {
	m := &fakeModel{cols: cols, rows: rows}
	r.built = append(r.built, m)
	return screenOf(m), fakeSerializer{text: "REDRAW"}
}

func (*recordingRenderer) NewEmitter() diff.Emitter {
	return fakeEmitter{}
}

func (*recordingRenderer) GridBytes(
	cols int,
	rows int,
) int64 {
	return 0
}

type fakeEmitter struct{}

func (fakeEmitter) Invalidate() {}

func (fakeEmitter) Prime(screen.Screen) {}

func (fakeEmitter) Emit(screen.Screen) (
	data []byte,
	needKeyframe bool,
) {
	return nil, true
}

func testEnv() []string {
	return append(os.Environ(),
		"PS1="+shellPrompt,
		"ENV=",
		"BASH_ENV=",
	)
}

func newTestSession(
	t *testing.T,
	id string,
	dir string,
) (
	*Session,
	error,
) {
	t.Helper()
	return New(newRealRenderer(), id, "/bin/sh", dir, "", testEnv(), 80, 24, 0)
}

func newLiveBareSession(
	t *testing.T,
	id string,
	scrollback int,
) (s *Session) {
	t.Helper()
	s = newBareSession(newRealRenderer(), id, "/bin/sh", t.TempDir(), "")
	s.model, s.serializer = newRealRenderer().NewScreen(80, 24, scrollback)
	return s
}

func newFakeBareSession(
	t *testing.T,
	id string,
	display screen.Screen,
) (s *Session) {
	t.Helper()
	s = newBareSession(fixedRenderer{screen: display, serializer: fakeSerializer{text: "REDRAW"}}, id, "/bin/sh", t.TempDir(), "")
	s.model = display
	return s
}

func closedFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.Open(os.DevNull)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	return f
}

func stripANSI(b []byte) string {
	var out strings.Builder
	for i := 0; i < len(b); {
		i = stripStep(&out, b, i)
	}
	return out.String()
}

func stripStep(
	out *strings.Builder,
	b []byte,
	i int,
) int {
	if b[i] != 0x1b {
		keepPrintable(out, b[i])
		return i + 1
	}
	i++
	if i >= len(b) {
		return i
	}
	switch b[i] {
	case '[':
		return skipCSI(b, i+1)
	case ']', 'P', 'X', '^', '_':
		return skipString(b, i+1)
	case '(', ')', '*', '+':
		return i + 2
	}
	return i + 1
}

func keepPrintable(
	out *strings.Builder,
	c byte,
) {
	if c == '\n' || c >= 0x20 {
		out.WriteByte(c)
	}
}

func isCSIParameter(c byte) bool {
	return c < '@' || c > '~'
}

func skipCSI(
	b []byte,
	i int,
) int {
	for i < len(b) && isCSIParameter(b[i]) {
		i++
	}
	return i + 1
}

func endsWithST(
	b []byte,
	i int,
) bool {
	if i+1 >= len(b) {
		return false
	}
	return b[i] == 0x1b && b[i+1] == '\\'
}

func skipString(
	b []byte,
	i int,
) int {
	for ; i < len(b); i++ {
		if b[i] == 0x07 {
			return i + 1
		}
		if endsWithST(b, i) {
			return i + 2
		}
	}
	return i
}

func screenText(s *Session) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return stripANSI(s.serializeLocked())
}

func screenReady(
	s *Session,
	pred func(string) bool,
) bool {
	return pred(screenText(s))
}

func awaitOutput(
	t *testing.T,
	s *Session,
	pred func(string) bool,
	what string,
) {
	t.Helper()
	select {
	case <-s.pumpNotify:
	case <-s.Done():
		require.True(t, screenReady(s, pred), "session exited before %s\nscreen:\n%s", what, screenText(s))
	}
}

func waitScreen(
	t *testing.T,
	s *Session,
	pred func(string) bool,
	what string,
) {
	t.Helper()
	for !screenReady(s, pred) {
		awaitOutput(t, s, pred, what)
	}
}

func waitPrompt(
	t *testing.T,
	s *Session,
) {
	t.Helper()
	waitScreen(t, s, func(scr string) bool {
		return strings.Contains(scr, shellPrompt)
	}, "the shell to print its first prompt")
}

func waitIdlePrompt(
	t *testing.T,
	s *Session,
) {
	t.Helper()
	waitPrompt(t, s)
	require.True(t, s.IsIdle(),
		"a shell sitting at its prompt is the foreground process group, so it must report idle")
}

func runShell(
	t *testing.T,
	s *Session,
	cmd string,
) {
	t.Helper()
	n := rand.Uint32()
	tok := fmt.Sprintf("MK%dEND", n)
	line := fmt.Sprintf("%s; printf '%%s%%s\\n' MK%d END\n", cmd, n)
	require.NoError(t, s.Write([]byte(line)), "write %q to the shell", cmd)
	waitScreen(t, s, func(scr string) bool {
		return promptAfter(scr, tok)
	}, fmt.Sprintf("command %q to finish and the prompt to return", cmd))
}

func promptAfter(
	output string,
	token string,
) bool {
	i := strings.LastIndex(output, token)
	return i >= 0 && strings.Contains(output[i+len(token):], shellPrompt)
}

func startForeground(
	t *testing.T,
	s *Session,
) {
	t.Helper()
	n := rand.Uint32()
	tok := fmt.Sprintf("FG%dON", n)
	line := fmt.Sprintf("( printf '%%s%%s\\n' FG%d ON; exec sleep 9999 )\n", n)
	require.NoError(t, s.Write([]byte(line)), "start the foreground child")
	waitScreen(t, s, func(scr string) bool {
		return strings.Contains(scr, tok)
	}, "the foreground child to announce itself")
	require.False(t, s.IsIdle(),
		"the child's first output byte must already prove it owns the terminal")
}

func foregroundSampled(s *Session) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.lastFgSampleAt.IsZero()
}

func waitForegroundSampled(
	t *testing.T,
	s *Session,
) {
	t.Helper()
	for !foregroundSampled(s) {
		select {
		case <-s.pumpNotify:
		case <-s.Done():
			require.True(t, foregroundSampled(s), "session exited before the pump sampled the foreground process group")
		}
	}
}

func waitFrame(
	t *testing.T,
	ch <-chan frame.Output,
) (
	frame.Output,
	bool,
) {
	t.Helper()
	f, ok := <-ch
	return f, ok
}

func containsAny(
	data string,
	wants []string,
) bool {
	return slices.ContainsFunc(wants, func(want string) bool {
		return strings.Contains(data, want)
	})
}

func collectUntil(
	t *testing.T,
	ch <-chan frame.Output,
	wants ...string,
) (data string) {
	t.Helper()
	for !containsAny(data, wants) {
		f, ok := <-ch
		require.True(t, ok, "client channel closed before any of %q arrived; saw: %q", wants, data)
		data += string(f.Data)
	}
	return data
}

func drainFrames(ch <-chan frame.Output) {
	for len(ch) > 0 {
		<-ch
	}
}

func quiesce(
	t *testing.T,
	s *Session,
	ch <-chan frame.Output,
) {
	t.Helper()
	waitPrompt(t, s)
	drainFrames(ch)
}

func containsBytes(
	haystack []byte,
	needle string,
) bool {
	return bytes.Contains(haystack, []byte(needle))
}

func firstLine(b []byte) string {
	line, _, _ := strings.Cut(string(b), "\n")
	return line
}

func altBit(blob []byte) string {
	fields := strings.Fields(firstLine(blob))
	if len(fields) < 4 {
		return ""
	}
	return fields[3]
}

func stopTimer(
	t *testing.T,
	s *Session,
) {
	t.Helper()
	t.Cleanup(func() {
		s.mu.Lock()
		s.stopEmitTimerLocked()
		s.mu.Unlock()
	})
}

func fixedGroup(
	pgid int,
	err error,
) func(int) (int, error) {
	return func(int) (
		int,
		error,
	) {
		return pgid, err
	}
}

func fixedForeground(
	pgid int,
	err error,
) func(*os.File) (int, error) {
	return func(*os.File) (
		int,
		error,
	) {
		return pgid, err
	}
}
