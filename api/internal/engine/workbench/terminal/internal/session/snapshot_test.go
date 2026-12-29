package session

import (
	"bytes"
	"context"
	"errors"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"

	"github.com/creack/pty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const altMarker = "ALTFRAME"

type interleaveModel struct {
	fakeModel
	mu         sync.Mutex
	alt        bool
	serEntered chan struct{}
	serRelease chan struct{}
}

func (m *interleaveModel) enterAlt() {
	m.mu.Lock()
	m.alt = true
	m.mu.Unlock()
}

func (m *interleaveModel) leaveAlt() {
	m.mu.Lock()
	m.alt = false
	m.mu.Unlock()
}

func (m *interleaveModel) isAlt() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.alt
}

func (m *interleaveModel) armSerialize() (
	entered chan struct{},
	release chan struct{},
) {
	entered = make(chan struct{})
	release = make(chan struct{})
	m.mu.Lock()
	m.serEntered, m.serRelease = entered, release
	m.mu.Unlock()
	return entered, release
}

func (m *interleaveModel) disarmSerialize() {
	m.mu.Lock()
	m.serEntered, m.serRelease = nil, nil
	m.mu.Unlock()
}

func (m *interleaveModel) takeGate() (
	entered chan struct{},
	release chan struct{},
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entered, release = m.serEntered, m.serRelease
	m.serEntered, m.serRelease = nil, nil
	return entered, release
}

func (m *interleaveModel) Write(p []byte) {
	if bytes.Contains(p, []byte(altMarker)) {
		m.enterAlt()
	}
}

func (m *interleaveModel) OnForegroundReset() {
	m.leaveAlt()
}

func (m *interleaveModel) HeaderState() (
	cols int,
	rows int,
	alt bool,
	scrollbackLines int,
) {
	return 80, 24, m.isAlt(), 500
}

type interleaveSerializer struct {
	m *interleaveModel
}

func (s interleaveSerializer) Serialize(screen.Screen) []byte {
	entered, release := s.m.takeGate()
	if entered != nil {
		close(entered)
		<-release
	}
	if s.m.isAlt() {
		return []byte("\x1b[?1049h" + altMarker)
	}
	return []byte("\x1b[2J\x1b[Hprimary-with-scrollback")
}

func suspendWhileAltFrameRaces(
	s *Session,
	m *interleaveModel,
	notice []byte,
) []byte {
	m.enterAlt()
	entered, release := m.armSerialize()
	blobCh := make(chan []byte, 1)
	go func() { blobCh <- s.ForceSuspendSnapshot(notice) }()
	<-entered
	pumped := make(chan struct{})
	go func() {
		s.pumpStep([]byte(altMarker))
		close(pumped)
	}()
	runtime.Gosched()
	close(release)
	blob := <-blobCh
	<-pumped
	return blob
}

func TestSnapshot(t *testing.T) {
	t.Run("tracks changes and reuses the cache", func(t *testing.T) {
		s, err := newTestSession(t, "sid-change", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		waitPrompt(t, s)

		b1, c1 := s.Snapshot()
		require.True(t, c1)
		b2, c2 := s.Snapshot()

		assert.False(t, c2, "an immediate re-snapshot with no new output must reuse the cache")
		assert.Equal(t, b1, b2)

		runShell(t, s, "echo changedmarker")
		b3, c3 := s.Snapshot()
		assert.True(t, c3)
		assert.Contains(t, string(b3), "changedmarker")
	})

	t.Run("carries the screen size and scrollback header", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-header", 123)

		blob, changed := s.Snapshot()

		assert.True(t, changed)
		assert.True(t, strings.HasPrefix(string(blob), "CRWB1 80 24 0 "), "got %q", firstLine(blob))
	})
}

func TestInjectLocal(t *testing.T) {
	t.Run("surfaces in the blob and never on the wire", func(t *testing.T) {
		s, err := newTestSession(t, "sid-inject", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		waitPrompt(t, s)
		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)
		snap, ok := waitFrame(t, ch)
		require.True(t, ok)
		require.True(t, snap.Snapshot)
		require.Empty(t, ch)

		s.InjectLocal([]byte("INJECTED_NOTE_42\r\n"))

		require.Empty(t, ch, "InjectLocal must never fan out to a live client")
		blob, changed := s.Snapshot()
		assert.True(t, changed)
		assert.Contains(t, string(blob), "INJECTED_NOTE_42")
	})

	t.Run("leaves the alternate screen before the notice", func(t *testing.T) {
		s, err := newTestSession(t, "sid-inject-alt", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		waitPrompt(t, s)

		s.InjectLocal([]byte("\x1b[?1049h"))
		s.InjectLocal([]byte("ALT_EXIT_NOTE\r\n"))

		blob, _ := s.Snapshot()
		assert.Equal(t, "0", altBit(blob))
		assert.NotContains(t, string(blob), "\x1b[?1049h")
		assert.Contains(t, string(blob), "ALT_EXIT_NOTE")
	})

	t.Run("an empty screen is left alone", func(t *testing.T) {
		s := newBareSession(newRealRenderer(), "sid-inject-none", "/bin/sh", t.TempDir(), "")

		assert.NotPanics(t, func() { s.InjectLocal([]byte("note")) })
	})
}

func TestForceSuspendSnapshot(t *testing.T) {
	t.Run("is primary and carries the notice", func(t *testing.T) {
		s, err := newTestSession(t, "sid-force", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		waitPrompt(t, s)
		s.InjectLocal([]byte("\x1b[?1049h"))

		blob := s.ForceSuspendSnapshot([]byte("\r\n[crowbar] SUSPEND_NOTE_9\r\n"))

		assert.True(t, strings.HasPrefix(string(blob), "CRWB1 "))
		assert.Contains(t, string(blob), "SUSPEND_NOTE_9")
		assert.NotContains(t, string(blob), "\x1b[?1049h")
		assert.Equal(t, "0", altBit(blob))
	})

	t.Run("a racing alt frame never reaches the suspended blob", func(t *testing.T) {
		m := &interleaveModel{}
		renderer := fixedRenderer{screen: screenOf(m), serializer: interleaveSerializer{m: m}}
		s, err := New(renderer, "sid-forcesuspend-race", "/bin/sh", t.TempDir(), "", testEnv(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		waitForegroundSampled(t, s)
		notice := []byte("\r\n[crowbar] session suspended\r\n")

		const iterations = 64
		for i := 0; i < iterations; i++ {
			blob := suspendWhileAltFrameRaces(s, m, notice)

			assert.NotContains(t, string(blob), "\x1b[?1049h", "iter %d", i)
			assert.Contains(t, string(blob), "primary-with-scrollback", "iter %d", i)
			assert.Contains(t, string(blob), "CRWB1 80 24 0 500", "iter %d", i)
		}

		m.disarmSerialize()
		reSnap, changed := s.Snapshot()
		assert.True(t, changed)
		assert.Contains(t, string(reSnap), "\x1b[?1049h")
	})
}

func TestDropCachedBlob(t *testing.T) {
	s, err := newTestSession(t, "sid-drop", t.TempDir())
	require.NoError(t, err)
	t.Cleanup(s.Kill)
	waitPrompt(t, s)
	b1, _ := s.Snapshot()
	require.NotEmpty(t, b1)

	reclaimed := s.DropCachedBlob()

	assert.Equal(t, int64(len(b1)), reclaimed)
	_, changed := s.Snapshot()
	assert.True(t, changed, "after dropping the cache the next snapshot must re-serialize")
	s.DropCachedBlob()
	assert.Zero(t, s.DropCachedBlob(), "a second drop with nothing cached reclaims nothing")
}

func parkFrameClock(
	t *testing.T,
	s *Session,
) {
	t.Helper()
	s.lastEmitAt = s.now().Add(time.Hour)
	stopTimer(t, s)
}

func TestScreenText(t *testing.T) {
	t.Run("a session without a model is unchanged", func(t *testing.T) {
		s := newBareSession(newRealRenderer(), "sid-screen-placeholder", "/bin/sh", t.TempDir(), "")

		text, gen, changed := s.ScreenText(42)

		assert.Empty(t, text)
		assert.Zero(t, gen)
		assert.False(t, changed)
	})

	t.Run("the first read reports changed then unchanged", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-screen-first-read", 0)
		parkFrameClock(t, s)
		s.pumpStep([]byte("hello screen"))

		text, gen1, changed := s.ScreenText(0)
		require.True(t, changed)
		assert.Contains(t, text, "hello screen")
		assert.NotZero(t, gen1)

		text, gen2, changed := s.ScreenText(gen1)
		assert.False(t, changed)
		assert.Empty(t, text)
		assert.Equal(t, gen1, gen2)
	})

	t.Run("the generation advances on new output", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-screen-advances", 0)
		parkFrameClock(t, s)
		s.pumpStep([]byte("first"))
		_, gen1, _ := s.ScreenText(0)

		s.pumpStep([]byte(" second"))

		text, gen2, changed := s.ScreenText(gen1)
		require.True(t, changed)
		assert.Greater(t, gen2, gen1)
		assert.Contains(t, text, "first second")
	})

	t.Run("a model that cannot render text degrades gracefully", func(t *testing.T) {
		s := newFakeBareSession(t, "sid-screen-no-reader", screenOf(&fakeModel{cols: 80, rows: 24}))
		parkFrameClock(t, s)
		s.pumpStep([]byte("irrelevant"))

		text, gen, changed := s.ScreenText(0)

		assert.Empty(t, text)
		assert.NotZero(t, gen)
		assert.False(t, changed)
	})
}

func TestScreenState(t *testing.T) {
	t.Run("a session without a model is unavailable", func(t *testing.T) {
		s := newBareSession(newRealRenderer(), "sid-state-placeholder", "/bin/sh", t.TempDir(), "")

		_, ok := s.ScreenState()

		assert.False(t, ok)
	})

	t.Run("text, cursor and paste mode are read together", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-state-live", 0)
		parkFrameClock(t, s)
		s.pumpStep([]byte("\x1b[?2004h❯ \x1b[2mgo\x1b[22m\x1b[2D"))

		st, ok := s.ScreenState()

		require.True(t, ok)
		assert.Equal(t, "❯ go", strings.SplitN(st.Text, "\n", 2)[0])
		assert.Equal(t, 0, st.CursorRow)
		assert.Equal(t, 2, st.CursorCol)
		assert.Equal(t, []bool{false, false, true, true, false}, st.Faint[0][:5])
		assert.True(t, st.BracketedPaste)
	})

	t.Run("a model that cannot report state does not fabricate one", func(t *testing.T) {
		s := newFakeBareSession(t, "sid-state-no-reader", screenOf(&fakeModel{cols: 80, rows: 24}))

		st, ok := s.ScreenState()

		assert.False(t, ok)
		assert.Equal(t, terminal.ScreenState{}, st)
	})
}

func TestHealth(t *testing.T) {
	healthy := &fakeHealthyModel{fakeModel: fakeModel{cols: 80, rows: 24, degraded: true, parsePanic: 3}}
	tests := []struct {
		name         string
		screen       screen.Screen
		wantDegraded bool
		wantPanics   int
	}{
		{name: "a degraded model surfaces", screen: screenOf(healthy), wantDegraded: true, wantPanics: 3},
		{name: "a model without health is clean", screen: screenOf(&fakeModel{cols: 80, rows: 24})},
		{name: "a healthy model is clean", screen: screenOf(&fakeHealthyModel{fakeModel: fakeModel{cols: 80, rows: 24}})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newFakeBareSession(t, "sid-health", tt.screen)

			degraded, panics := s.Health()

			assert.Equal(t, tt.wantDegraded, degraded)
			assert.Equal(t, tt.wantPanics, panics)
		})
	}
}

func TestModelBytes(t *testing.T) {
	s := newLiveBareSession(t, "sid-model-bytes", 200)
	s.lastBlob = make([]byte, 10)

	assert.GreaterOrEqual(t, s.ModelBytes(), int64(10))
}

func shows(
	text string,
) func(terminal.ScreenState) bool {
	return func(shown terminal.ScreenState) bool { return strings.Contains(shown.Text, text) }
}

func looking(
	looked chan<- struct{},
	ready func(terminal.ScreenState) bool,
) func(terminal.ScreenState) bool {
	return func(shown terminal.ScreenState) bool {
		select {
		case looked <- struct{}{}:
		default:
		}
		return ready(shown)
	}
}

func TestAwaitScreen_ReturnsOnceTheScreenShowsWhatIsAwaited(t *testing.T) {
	s := newLiveBareSession(t, "await-shown", 0)
	looked := make(chan struct{}, 1)
	waited := make(chan error, 1)
	go func() { waited <- s.AwaitScreen(t.Context(), looking(looked, shows("second"))) }()

	<-looked
	s.pumpStep([]byte("first "))
	s.pumpStep([]byte("second"))

	require.NoError(t, <-waited)
}

func TestAwaitScreen_EndsWithTheContextOrTheSession(t *testing.T) {
	stopped := errors.New("stopped")
	ended, end := context.WithCancelCause(t.Context())
	end(stopped)
	s := newLiveBareSession(t, "await-ended", 0)
	require.ErrorIs(t, s.AwaitScreen(ended, shows("never")), stopped)

	close(s.done)

	require.ErrorIs(t, s.AwaitScreen(t.Context(), shows("never")), terminal.ErrSessionNotFound)
}

type cutFrame struct {
	first, redraw string
}

func workingFrame() cutFrame {
	const footer = "  ⏵⏵ auto mode on · esc to interrupt"
	rows := func(answer string) string {
		return strings.Join([]string{answer, strings.Repeat("─", 80), "❯\u00a0", strings.Repeat("─", 80), footer}, "\r\n") + "\x1b[2A\r\x1b[2C"
	}
	return cutFrame{
		first:  rows("⏺ job 1"),
		redraw: "\x1b[2B" + strings.Repeat("\x1b[2K\x1b[1A", 4) + "\x1b[2K\r" + rows("⏺ job 2 — naïve"),
	}
}

func (f cutFrame) published(
	t *testing.T,
	pieces ...string,
) (seen []terminal.ScreenState) {
	t.Helper()
	s := newLiveBareSession(t, "sid-cut", 0)
	parkFrameClock(t, s)
	s.pumpStep([]byte(f.first))
	looked := make(chan terminal.ScreenState, len(pieces)+2)
	waited := make(chan error, 1)
	go func() {
		waited <- s.AwaitScreen(t.Context(), func(shown terminal.ScreenState) bool {
			looked <- shown
			return strings.Contains(shown.Text, "the end")
		})
	}()
	seen = append(seen, <-looked)
	s.ptmx = openPTY(t)
	for index, piece := range pieces {
		s.outputReady = func(*os.File) bool { return index < len(pieces)-1 }
		s.pumpStep([]byte(piece))
		glance, ok := s.ScreenState()
		require.True(t, ok)
		require.Equal(t, index < len(pieces)-1, glance.Unfinished)
	}
	seen = append(seen, <-looked)
	s.pumpStep([]byte("the end"))
	require.NoError(t, <-waited)
	return seen
}

func TestRegression_ARedrawThatArrivesInPiecesIsPublishedOnlyWhole(t *testing.T) {
	frame := workingFrame()
	whole := frame.published(t, frame.redraw)
	require.Contains(t, whole[1].Text, "job 2")
	for cut := 1; cut < len(frame.redraw); cut++ {
		assert.Equal(t, whole, frame.published(t, frame.redraw[:cut], frame.redraw[cut:]), "cut after byte %d", cut)
	}
}

func TestRegression_ARedrawInThreeFullReadsIsPublishedOnlyWhole(t *testing.T) {
	const read = 1024
	frame := workingFrame()
	frame.redraw = "\x1b[H" + strings.Repeat("\x1b[38;5;12mwords\x1b[0m \x1b[K", 128)[:3*read-len(frame.redraw)-3] + frame.redraw
	require.Len(t, frame.redraw, 3*read)
	whole := frame.published(t, frame.redraw)

	assert.Equal(t, whole, frame.published(t, frame.redraw[:read], frame.redraw[read:2*read], frame.redraw[2*read:]))
}

func TestScreenState_IsUnfinishedWhileSomethingIsOpen(t *testing.T) {
	tests := []struct {
		name, open, close string
	}{
		{name: "a control sequence", open: "\x1b[2", close: "K"},
		{name: "a title", open: "\x1b]0;wor", close: "king\x07"},
		{name: "a device string", open: "\x1bP+q54", close: "\x1b\\"},
		{name: "a character set", open: "\x1b(", close: "B"},
		{name: "an escape with an intermediate", open: "\x1b#", close: "8"},
		{name: "a two byte character", open: "\xc3", close: "\xa9"},
		{name: "a three byte character", open: "\xe2\x9d", close: "\xaf"},
		{name: "a four byte character", open: "\xf0", close: "\x9f\x98\x80"},
		{name: "a synchronized update", open: "\x1b[?2026h\x1b[2J", close: "words\x1b[?2026l"},
		{name: "a synchronized update a reset ends", open: "\x1b[?2026h\x1b[2J", close: "\x1bc"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newLiveBareSession(t, "sid-open", 0)
			parkFrameClock(t, s)
			s.pumpStep([]byte("before"))
			_, seen, _ := s.ScreenText(0)

			s.pumpStep([]byte(tc.open))

			half, _ := s.ScreenState()
			assert.True(t, half.Unfinished)
			text, gen, changed := s.ScreenText(seen)
			assert.Empty(t, text)
			assert.Equal(t, seen, gen)
			assert.False(t, changed)
			s.pumpStep([]byte(tc.close))
			whole, _ := s.ScreenState()
			assert.False(t, whole.Unfinished)
			_, _, changed = s.ScreenText(seen)
			assert.True(t, changed)
		})
	}
}

func TestRegression_AResizeThatCutsTheFooterIsNoPictureOfTheCLI(t *testing.T) {
	frame := workingFrame()
	tests := []struct {
		name       string
		cols, rows uint16
		unfinished bool
	}{
		{name: "narrower than the footer", cols: 30, rows: 24, unfinished: true},
		{name: "no room below the input line", cols: 80, rows: 4, unfinished: true},
		{name: "wider", cols: 120, rows: 24},
		{name: "higher", cols: 80, rows: 40},
		{name: "only empty rows go", cols: 80, rows: 12},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newLiveBareSession(t, "sid-resized", 100)
			parkFrameClock(t, s)
			s.outputReady = nothingReady
			s.ptmx = openPTY(t)
			s.pumpStep([]byte(frame.first))

			require.NoError(t, s.Resize(tc.cols, tc.rows))

			resized, _ := s.ScreenState()
			assert.Equal(t, tc.unfinished, resized.Unfinished, resized.Text)
			s.pumpStep([]byte("\x1b[2J" + frame.first))
			redrawn, _ := s.ScreenState()
			assert.False(t, redrawn.Unfinished)
		})
	}
}

func TestLastScreenText_IsWhatThereIsEvenIfUnfinished(t *testing.T) {
	s := newLiveBareSession(t, "sid-last", 0)
	parkFrameClock(t, s)
	assert.Empty(t, newBareSession(newRealRenderer(), "sid-none", "/bin/sh", t.TempDir(), "").LastScreenText())

	s.pumpStep([]byte("refused: no such session\x1b["))

	assert.Contains(t, s.LastScreenText(), "refused: no such session")
}

func nothingReady(
	*os.File,
) bool {
	return false
}

func openPTY(
	t *testing.T,
) *os.File {
	t.Helper()
	ptmx, slave, err := pty.Open()
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, slave.Close())
		assert.NoError(t, ptmx.Close())
	})
	return ptmx
}
