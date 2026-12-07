package session

import (
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func attachQuiet(
	t *testing.T,
	id string,
) (
	*Session,
	<-chan OutputFrame,
) {
	t.Helper()
	s, err := New(realRenderer{}, id, "/bin/sh", t.TempDir(), "", testEnv(), 50, 10, 200)
	require.NoError(t, err)
	t.Cleanup(s.Kill)
	ch, err := s.Attach()
	require.NoError(t, err)
	t.Cleanup(func() { s.Detach(ch) })
	quiesce(t, s, ch)
	runShell(t, s, "printf '%s\\n' https://example.com/"+strings.Repeat("x", 45))
	parkShell(t, s)
	s.mu.Lock()
	s.flushPendingEmitLocked()
	s.mu.Unlock()
	drainFrames(ch)
	return s, ch
}

func parkShell(
	t *testing.T,
	s *Session,
) {
	t.Helper()
	tok := fmt.Sprintf("PK%dON", time.Now().UnixNano())
	line := fmt.Sprintf("( printf '%%s%%s' %s ON; exec sleep 9999 )\n", strings.TrimSuffix(tok, "ON"))
	require.NoError(t, s.Write([]byte(line)))
	waitScreen(t, s, func(scr string) bool { return strings.Contains(scr, tok) }, "the parked child to announce itself")
}

func assertRebuilds(
	t *testing.T,
	s *Session,
	f OutputFrame,
	cols int,
	rows int,
) {
	t.Helper()
	require.True(t, f.Snapshot, "a resize frame is a keyframe")
	replay, ser := realRenderer{}.NewScreen(cols, rows, 200)
	defer replay.Close()
	replay.Write(f.Data)
	s.mu.Lock()
	want := ser.Serialize(s.model)
	s.mu.Unlock()
	assert.Equal(t, string(want), string(ser.Serialize(replay)), "the keyframe rebuilds the reflowed screen and cursor")
}

func takeFrames(ch <-chan OutputFrame) (frames []OutputFrame) {
	for len(ch) > 0 {
		frames = append(frames, <-ch)
	}
	return frames
}

func dragResize(
	t *testing.T,
	s *Session,
	ch <-chan OutputFrame,
) {
	t.Helper()
	for cols := uint16(51); cols <= 74; cols++ {
		require.NoError(t, s.Resize(cols, 10))
		s.pumpStep([]byte("."))
		time.Sleep(16 * time.Millisecond)
		synctest.Wait()
		require.Empty(t, ch, "no frame while the drag is under way (%d cols)", cols)
	}
}

func TestSettleEmit(t *testing.T) {
	t.Run("a resize sends the reflowed keyframe once it settles", func(t *testing.T) {
		s, ch := attachQuiet(t, "sid-md-resize")
		synctest.Test(t, func(t *testing.T) {
			stopTimer(t, s)
			require.NoError(t, s.Resize(74, 10))
			require.Empty(t, ch, "the keyframe waits for the resizes to settle")

			time.Sleep(resizeSettle)
			synctest.Wait()

			frames := takeFrames(ch)
			require.Len(t, frames, 1)
			assertRebuilds(t, s, frames[0], 74, 10)
		})
	})

	t.Run("a resize burst sends one keyframe", func(t *testing.T) {
		s, ch := attachQuiet(t, "sid-md-resize-burst")
		synctest.Test(t, func(t *testing.T) {
			stopTimer(t, s)
			s.mu.Lock()
			s.lastEmitAt = time.Time{}
			s.mu.Unlock()
			dragResize(t, s, ch)

			time.Sleep(resizeSettle)
			synctest.Wait()

			frames := takeFrames(ch)
			require.Len(t, frames, 1)
			assertRebuilds(t, s, frames[0], 74, 10)
		})
	})

	t.Run("a redraw after the keyframe is a diff", func(t *testing.T) {
		s, ch := attachQuiet(t, "sid-md-resize-late")
		synctest.Test(t, func(t *testing.T) {
			stopTimer(t, s)
			require.NoError(t, s.Resize(74, 10))
			time.Sleep(resizeSettle)
			synctest.Wait()
			keyframe := takeFrames(ch)
			require.Len(t, keyframe, 1)

			time.Sleep(minEmitInterval)
			s.pumpStep([]byte("\r" + shellPrompt + "\x1b[K"))

			late := takeFrames(ch)
			require.Len(t, late, 1)
			require.False(t, late[0].Snapshot)
			replay := OutputFrame{Data: append(keyframe[0].Data, late[0].Data...), Snapshot: true}
			assertRebuilds(t, s, replay, 74, 10)
		})
	})

	t.Run("a timer that was replaced sends nothing", func(t *testing.T) {
		s, ch := attachQuiet(t, "sid-md-stale-timer")
		synctest.Test(t, func(t *testing.T) {
			stopTimer(t, s)
			require.NoError(t, s.Resize(74, 10))
			s.mu.Lock()
			replaced := s.emitTimer
			s.mu.Unlock()
			require.NoError(t, s.Resize(80, 12))

			s.mu.Lock()
			s.emitDueLocked(replaced)
			s.mu.Unlock()
			require.Empty(t, takeFrames(ch), "the resize that replaced the timer is still settling")

			time.Sleep(resizeSettle)
			synctest.Wait()

			frames := takeFrames(ch)
			require.Len(t, frames, 1)
			assertRebuilds(t, s, frames[0], 80, 12)
		})
	})

	t.Run("a same-size resize sends nothing", func(t *testing.T) {
		s, ch := attachQuiet(t, "sid-md-resize-same")
		synctest.Test(t, func(t *testing.T) {
			stopTimer(t, s)
			require.NoError(t, s.Resize(50, 10))

			time.Sleep(resizeSettle)
			synctest.Wait()

			require.Empty(t, ch)
		})
	})

	t.Run("a resize with no client schedules nothing", func(t *testing.T) {
		s, ch := attachQuiet(t, "sid-md-resize-none")
		s.Detach(ch)
		synctest.Test(t, func(t *testing.T) {
			stopTimer(t, s)
			require.NoError(t, s.Resize(74, 10))

			s.mu.Lock()
			defer s.mu.Unlock()
			require.Nil(t, s.emitTimer)
		})
	})
}

func armedTrailingTimer(
	t *testing.T,
	s *Session,
	ch <-chan OutputFrame,
	pending string,
) {
	t.Helper()
	pinned := time.Now()
	s.now = func() time.Time { return pinned }
	_, ok := waitFrame(t, ch)
	require.True(t, ok, "attach must deliver an initial snapshot")
	s.pumpStep([]byte("echo A\n"))
	_, ok = waitFrame(t, ch)
	require.True(t, ok, "first chunk must emit immediately (cold clock)")
	s.mu.Lock()
	s.lastEmitAt = pinned.Add(time.Hour)
	s.mu.Unlock()
	s.pumpStep([]byte(pending))
	s.mu.Lock()
	armed := s.emitTimer != nil
	s.mu.Unlock()
	require.True(t, armed, "the second chunk must arm the trailing timer")
}

func TestFlushPendingEmit(t *testing.T) {
	t.Run("attach flushes the pending delta before rebasing", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-md-flush", 200)
		ch1, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch1)
		armedTrailingTimer(t, s, ch1, "PENDING-DELTA-XYZ")

		ch2, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch2)

		f1, ok := waitFrame(t, ch1)
		require.True(t, ok)
		assert.False(t, f1.Snapshot, "the flushed pending delta is an incremental diff")
		assert.Contains(t, string(f1.Data), "PENDING-DELTA-XYZ")
		f2, ok := waitFrame(t, ch2)
		require.True(t, ok)
		assert.True(t, f2.Snapshot)
		assert.Contains(t, string(f2.Data), "PENDING-DELTA-XYZ")
	})

	t.Run("attach disarms the stale trailing timer", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-md-attach-timer", 200)
		ch1, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch1)
		armedTrailingTimer(t, s, ch1, "echo B\n")

		ch2, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch2)

		s.mu.Lock()
		stillArmed := s.emitTimer != nil
		s.lastEmitAt = time.Time{}
		s.mu.Unlock()
		assert.False(t, stillArmed)
		_, ok := waitFrame(t, ch1)
		require.True(t, ok)
		f2, ok := waitFrame(t, ch2)
		require.True(t, ok)
		assert.True(t, f2.Snapshot)

		s.pumpStep([]byte("POST-ATTACH-BARRIER"))

		next, ok := waitFrame(t, ch1)
		require.True(t, ok)
		assert.Contains(t, string(next.Data), "POST-ATTACH-BARRIER")
	})

	t.Run("teardown stops the trailing timer", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-md-teardown-timer", 200)
		ch, err := s.Attach()
		require.NoError(t, err)
		armedTrailingTimer(t, s, ch, "echo B\n")

		require.NotPanics(t, s.Kill)
		<-s.Done()

		s.mu.Lock()
		stillArmed := s.emitTimer != nil
		s.mu.Unlock()
		assert.False(t, stillArmed)
		frames := 0
		for range ch {
			frames++
		}
		assert.Zero(t, frames, "no frame may arrive after teardown")
	})
}

func TestResetModelLocked(t *testing.T) {
	t.Run("the rebuilt model keeps answering device queries", func(t *testing.T) {
		renderer := &recordingRenderer{}
		s := newBareSession(renderer, "sid-md-sink-reset", "/bin/sh", t.TempDir(), "")
		s.model, s.serializer = renderer.NewScreen(80, 24, 200)
		s.replySink = func([]byte) {}

		s.mu.Lock()
		s.resetModelLocked()
		s.mu.Unlock()

		require.Len(t, renderer.built, 2)
		assert.True(t, renderer.built[0].closed.Load(), "the corrupt model is closed")
		assert.NotNil(t, renderer.built[1].sink, "the rebuilt model must answer device queries")
		_, panics := s.Health()
		assert.Equal(t, 1, panics)
	})

	t.Run("a panic while writing rebuilds the model and keyframes", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-backstop", 200)
		s.cols, s.rows, s.scrollback = 80, 24, 200
		original := s.model.Input
		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)
		_, ok := waitFrame(t, ch)
		require.True(t, ok)
		s.pumpStep([]byte("BEFORE"))
		_, ok = waitFrame(t, ch)
		require.True(t, ok)

		s.mu.Lock()
		s.mutateModelLocked(crash)
		rebuilt := s.model.Input != original
		s.mu.Unlock()
		require.True(t, rebuilt)
		_, panics := s.Health()
		assert.Equal(t, 1, panics)

		s.pumpStep([]byte("AFTER"))
		f, ok := waitFrame(t, ch)
		require.True(t, ok)
		assert.True(t, f.Snapshot, "the first frame after the rebuild must be a keyframe")
		assert.Contains(t, string(f.Data), "AFTER")
		assert.NotContains(t, string(f.Data), "BEFORE")
	})
}

func panickingRenderer(
	model *fakeModel,
	panics *panicSwitches,
) fixedRenderer {
	return fixedRenderer{screen: screenOf(model), serializer: fakeSerializer{panics: panics, text: "REDRAW"}}
}

func TestSerializeLocked(t *testing.T) {
	t.Run("a serializer panic rebuilds the model and still serves", func(t *testing.T) {
		panics := &panicSwitches{}
		model := &fakeModel{panics: panics, cols: 80, rows: 24}
		s, err := New(panickingRenderer(model, panics), "sid-modelpanic", "/bin/sh", t.TempDir(), "", testEnv(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		_, before := s.Health()

		panics.serialize.Store(true)
		ch, err := s.Attach()
		require.NoError(t, err, "Attach must succeed even when serialize panics")
		_, mid := s.Health()
		assert.Greater(t, mid, before)
		s.Detach(ch)

		panics.serialize.Store(false)
		ch2, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch2)
		f, ok := waitFrame(t, ch2)
		require.True(t, ok)
		assert.Equal(t, "REDRAW", string(f.Data))
		assert.False(t, isDone(s), "session closed after a recovered panic")
		require.NoError(t, s.Write([]byte("echo ok\n")))
	})

	t.Run("a resize panic is swallowed and counted", func(t *testing.T) {
		panics := &panicSwitches{}
		model := &fakeModel{panics: panics, cols: 80, rows: 24}
		s, err := New(panickingRenderer(model, panics), "sid-resizepanic", "/bin/sh", t.TempDir(), "", testEnv(), 80, 24, 0)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		_, before := s.Health()

		panics.resize.Store(true)

		require.NoError(t, s.Resize(100, 40))
		_, after := s.Health()
		assert.Greater(t, after, before)
	})
}
