package session

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/render"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"

	"github.com/stretchr/testify/require"
)

const shellPrompt = "<<CRWB-RDY>>"

func newRealRenderer() render.Renderer {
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
	serializer render.Serializer
}

func (r fixedRenderer) NewScreen(
	cols int,
	rows int,
	scrollbackLines int,
) (
	screen.Screen,
	render.Serializer,
) {
	return r.screen, r.serializer
}

func (fixedRenderer) NewEmitter() render.Emitter {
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
	render.Serializer,
) {
	m := &fakeModel{cols: cols, rows: rows}
	r.built = append(r.built, m)
	return screenOf(m), fakeSerializer{text: "REDRAW"}
}

func (*recordingRenderer) NewEmitter() render.Emitter {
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
	screen screen.Screen,
) (s *Session) {
	t.Helper()
	s = newBareSession(fixedRenderer{screen: screen, serializer: fakeSerializer{text: "REDRAW"}}, id, "/bin/sh", t.TempDir(), "")
	s.model = screen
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

func skipString(
	b []byte,
	i int,
) int {
	for ; i < len(b); i++ {
		if b[i] == 0x07 {
			return i + 1
		}
		if b[i] == 0x1b && i+1 < len(b) && b[i+1] == '\\' {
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
	screen string,
	token string,
) bool {
	i := strings.LastIndex(screen, token)
	return i >= 0 && strings.Contains(screen[i+len(token):], shellPrompt)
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
