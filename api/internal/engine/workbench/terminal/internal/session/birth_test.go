package session

import (
	"bytes"
	"image/color"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseBlob(t *testing.T) {
	tests := []struct {
		name     string
		blob     string
		cols     int
		rows     int
		scroll   int
		wantBody []byte
	}{
		{name: "valid header", blob: "CRWB1 100 40 1 5000\nhello world", cols: 100, rows: 40, scroll: 5000, wantBody: []byte("hello world")},
		{name: "no newline", blob: "no newline anywhere"},
		{name: "garbage header", blob: "garbage line\nmore bytes"},
		{name: "short header", blob: "CRWB1 100 40\nbody"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cols, rows, scroll, body := parseBlob([]byte(tt.blob))

			assert.Equal(t, tt.cols, cols)
			assert.Equal(t, tt.rows, rows)
			assert.Equal(t, tt.scroll, scroll)
			assert.Equal(t, tt.wantBody, body)
		})
	}
}

func TestResolveBirth(t *testing.T) {
	tests := []struct {
		name       string
		params     spawnParams
		cols       int
		rows       int
		scrollback int
		redraw     string
	}{
		{name: "zero values take defaults", params: spawnParams{}, cols: defaultCols, rows: defaultRows, scrollback: defaultScrollbackLines},
		{name: "explicit values are kept", params: spawnParams{Cols: 120, Rows: 50, ScrollbackLines: 500}, cols: 120, rows: 50, scrollback: 500},
		{name: "huge values are clamped", params: spawnParams{Cols: 1 << 20, Rows: 1 << 20}, cols: math.MaxUint16, rows: math.MaxUint16, scrollback: defaultScrollbackLines},
		{name: "blob header wins over params", params: spawnParams{Cols: 10, Rows: 10, Blob: []byte("CRWB1 100 40 0 77\nbody")}, cols: 100, rows: 40, scrollback: 77, redraw: "body"},
		{name: "unparseable blob falls back to defaults", params: spawnParams{Blob: []byte("junk")}, cols: defaultCols, rows: defaultRows, scrollback: defaultScrollbackLines},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cols, rows, scrollback, redraw := resolveBirth(tt.params)

			assert.Equal(t, tt.cols, cols)
			assert.Equal(t, tt.rows, rows)
			assert.Equal(t, tt.scrollback, scrollback)
			assert.Equal(t, tt.redraw, string(redraw))
		})
	}
}

func TestWinDim(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want uint16
	}{
		{name: "negative becomes one", in: -5, want: 1},
		{name: "zero becomes one", in: 0, want: 1},
		{name: "in range is kept", in: 80, want: 80},
		{name: "overflow saturates", in: math.MaxUint16 + 10, want: math.MaxUint16},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, winDim(tt.in))
		})
	}
}

func TestApplyBirthTheme(t *testing.T) {
	tests := []struct {
		name   string
		params spawnParams
		want   bool
	}{
		{name: "no theme is a no-op", params: spawnParams{}, want: false},
		{name: "theme reaches a theme-aware model", params: spawnParams{ThemeBg: color.Black, ThemeFg: color.White}, want: true},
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
			applyBirthTheme(screenOf(&fakeModel{}), spawnParams{ThemeBg: color.Black})
		})
	})

	t.Run("an empty screen is left alone", func(t *testing.T) {
		assert.NotPanics(t, func() {
			applyBirthTheme(Screen{}, spawnParams{ThemeBg: color.Black})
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
		s, err := New(realRenderer{}, "sid-defsize", "/bin/sh", t.TempDir(), "", os.Environ(), 0, 0, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		blob, _ := s.Snapshot()

		assert.True(t, strings.HasPrefix(string(blob), "CRWB1 80 24 0 10000\n"), "got %q", firstLine(blob))
	})

	t.Run("a model-driven session emits synthesized ANSI", func(t *testing.T) {
		s, err := New(realRenderer{}, "sid-md", "/bin/sh", t.TempDir(), "", testEnv(), 80, 24, 200)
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
		s, err := New(realRenderer{}, "sid-md-cpr", bash, t.TempDir(), "", os.Environ(), 80, 24, 200)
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
	s, err := New(realRenderer{}, id, "/bin/sh", t.TempDir(), "", os.Environ(), 80, 24, 0)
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
