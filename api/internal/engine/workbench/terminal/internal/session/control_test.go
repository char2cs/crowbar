package session

import (
	"bytes"
	"image/color"
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttach(t *testing.T) {
	t.Run("the first frame is a snapshot", func(t *testing.T) {
		s, err := newTestSession(t, "sid-snap-attach", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)

		f, ok := waitFrame(t, ch)

		require.True(t, ok)
		assert.True(t, f.Snapshot)
		assert.NotEmpty(t, f.Data)
	})

	t.Run("output reaches an attached client", func(t *testing.T) {
		s, err := newTestSession(t, "sid-2", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)

		require.NoError(t, s.Write([]byte("echo hello\n")))

		collectUntil(t, ch, "hello")
	})

	t.Run("a dead session refuses new clients", func(t *testing.T) {
		s, err := newTestSession(t, "sid-3", t.TempDir())
		require.NoError(t, err)
		s.Kill()
		<-s.Done()

		_, err = s.Attach()

		assert.Error(t, err)
	})

	t.Run("a re-attach serializes the screen behind a soft reset", func(t *testing.T) {
		s, err := newTestSession(t, "sid-5", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)
		require.NoError(t, s.Write([]byte("echo ringmarker\n")))
		collectUntil(t, ch, "ringmarker")
		s.Detach(ch)

		ch2, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch2)

		f, ok := waitFrame(t, ch2)
		require.True(t, ok)
		assert.True(t, containsBytes(f.Data, "ringmarker"), "got %q", f.Data)
		assert.True(t, containsBytes(f.Data, "\x1b[!p"), "got %q", f.Data)
	})

	t.Run("the attached count follows attach and detach", func(t *testing.T) {
		s, err := newTestSession(t, "sid-lifecycle", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		require.Equal(t, 0, s.AttachedCount())

		ch, err := s.Attach()
		require.NoError(t, err)
		require.Equal(t, 1, s.AttachedCount())

		s.Detach(ch)
		assert.Equal(t, 0, s.AttachedCount())
	})
}

func TestDetach(t *testing.T) {
	t.Run("closes the client channel", func(t *testing.T) {
		s, err := newTestSession(t, "sid-4", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)

		s.Detach(ch)

		drainUntilClosed(ch)
		assert.Zero(t, s.AttachedCount())
	})

	t.Run("an unknown channel is ignored", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-detach-unknown", 200)

		assert.NotPanics(t, func() { s.Detach(make(chan OutputFrame)) })
	})
}

func TestWrite(t *testing.T) {
	t.Run("a session that was killed is not live", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-write-killed", 200)
		s.Kill()

		err := s.Write([]byte("data"))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "session: write: session not live")
	})

	t.Run("a closed pty reports the write error", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-write-err", 200)
		s.ptmx = closedFile(t)

		err := s.Write([]byte("data"))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "session: write:")
	})
}

func TestResize(t *testing.T) {
	t.Run("a live session resizes", func(t *testing.T) {
		s, err := newTestSession(t, "sid-6", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		require.NoError(t, s.Resize(120, 40))

		cols, rows, _, _ := s.model.HeaderState()
		assert.Equal(t, 120, cols)
		assert.Equal(t, 40, rows)
	})

	t.Run("a killed session refuses", func(t *testing.T) {
		s, err := newTestSession(t, "sid-8", t.TempDir())
		require.NoError(t, err)
		s.Kill()
		<-s.Done()

		assert.Error(t, s.Resize(80, 24))
	})

	t.Run("a closed pty reports the setsize error", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-resize-err", 200)
		s.ptmx = closedFile(t)

		err := s.Resize(80, 24)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "session: resize:")
	})
}

type pipeDrainer struct {
	mu     sync.Mutex
	buf    bytes.Buffer
	notify chan struct{}
	done   chan struct{}
}

func (d *pipeDrainer) snapshot() []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	return bytes.Clone(d.buf.Bytes())
}

func startDrainer(r *os.File) (d *pipeDrainer) {
	d = &pipeDrainer{notify: make(chan struct{}, 1), done: make(chan struct{})}
	go d.drain(r)
	return d
}

func (d *pipeDrainer) drain(r *os.File) {
	defer close(d.done)
	chunk := make([]byte, 256)
	for {
		n, err := r.Read(chunk)
		d.record(chunk[:n])
		if err != nil {
			return
		}
	}
}

func (d *pipeDrainer) record(chunk []byte) {
	if len(chunk) == 0 {
		return
	}
	d.mu.Lock()
	d.buf.Write(chunk)
	d.mu.Unlock()
	select {
	case d.notify <- struct{}{}:
	default:
	}
}

func (d *pipeDrainer) has(want string) bool {
	return bytes.Contains(d.snapshot(), []byte(want))
}

func awaitDrained(
	t *testing.T,
	d *pipeDrainer,
	want string,
) {
	t.Helper()
	select {
	case <-d.notify:
	case <-d.done:
		require.True(t, d.has(want), "PTY closed before the report was written")
	}
}

func waitContains(
	t *testing.T,
	d *pipeDrainer,
	want string,
) {
	t.Helper()
	for !d.has(want) {
		awaitDrained(t, d, want)
	}
}

func reportCount(d *pipeDrainer) int {
	return bytes.Count(d.snapshot(), []byte("\x1b[?997"))
}

func newThemeTestSession(
	t *testing.T,
	id string,
) (
	*Session,
	*pipeDrainer,
) {
	t.Helper()
	s := newLiveBareSession(t, id, 200)
	pr, pw, err := os.Pipe()
	require.NoError(t, err)
	s.ptmx = pw
	s.startResponseSink(s.ptmx)
	d := startDrainer(pr)
	t.Cleanup(func() {
		s.Kill()
		require.NoError(t, pr.Close())
	})
	return s, d
}

func TestSetTheme(t *testing.T) {
	t.Run("notifies when mode 2031 is enabled", func(t *testing.T) {
		s, d := newThemeTestSession(t, "sid-theme-notify")
		s.pumpStep([]byte("\x1b[?2031h"))

		require.NoError(t, s.SetTheme(color.White, color.Black, ThemeDark))

		waitContains(t, d, "\x1b[?997;1n")
	})

	t.Run("does not notify before mode 2031 is enabled", func(t *testing.T) {
		s, d := newThemeTestSession(t, "sid-theme-nonotify")
		require.NoError(t, s.SetTheme(color.White, color.Black, ThemeDark))
		s.pumpStep([]byte("\x1b[?2031h"))

		require.NoError(t, s.SetTheme(color.White, color.Black, ThemeDark))
		waitContains(t, d, "\x1b[?997;1n")

		assert.Equal(t, 1, reportCount(d), "got %q", d.snapshot())
	})

	t.Run("dedupes the same polarity and notifies on a flip", func(t *testing.T) {
		s, d := newThemeTestSession(t, "sid-theme-dedupe")
		s.pumpStep([]byte("\x1b[?2031h"))
		require.NoError(t, s.SetTheme(color.White, color.Black, ThemeDark))
		waitContains(t, d, "\x1b[?997;1n")

		require.NoError(t, s.SetTheme(color.White, color.Black, ThemeDark))
		require.NoError(t, s.SetTheme(color.Black, color.White, ThemeLight))
		waitContains(t, d, "\x1b[?997;2n")

		assert.Equal(t, 2, reportCount(d), "got %q", d.snapshot())
	})

	t.Run("returns the error when the notification cannot be written", func(t *testing.T) {
		s, _ := newThemeTestSession(t, "sid-theme-notify-fail")
		s.pumpStep([]byte("\x1b[?2031h"))
		s.Kill()

		require.ErrorContains(t, s.SetTheme(color.White, color.Black, ThemeDark), "session not live")
	})

	t.Run("a model that is not theme-aware is a no-op", func(t *testing.T) {
		s := newFakeBareSession(t, "sid-theme-plain", screenOf(&fakeModel{cols: 80, rows: 24}))

		assert.NoError(t, s.SetTheme(color.White, color.Black, ThemeDark))
	})
}

func TestThemeNotifySeq(t *testing.T) {
	tests := []struct {
		name string
		mode ThemeMode
		want string
	}{
		{name: "dark", mode: ThemeDark, want: "\x1b[?997;1n"},
		{name: "light", mode: ThemeLight, want: "\x1b[?997;2n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(themeNotifySeq(tt.mode)))
		})
	}
}
