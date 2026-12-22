package session

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
)

func attachQuiet(
	t *testing.T,
	id string,
) (
	*Session,
	<-chan frame.Output,
) {
	t.Helper()
	s, err := New(newRealRenderer(), id, "/bin/sh", t.TempDir(), "", testEnv(), 50, 10, 200)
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
	f frame.Output,
	cols int,
	rows int,
) {
	t.Helper()
	require.True(t, f.Snapshot, "a resize frame is a keyframe")
	replay, ser := newRealRenderer().NewScreen(cols, rows, 200)
	defer replay.Close()
	replay.Write(f.Data)
	s.mu.Lock()
	want := ser.Serialize(s.model)
	s.mu.Unlock()
	assert.Equal(t, string(want), string(ser.Serialize(replay)), "the keyframe rebuilds the reflowed screen and cursor")
}

func takeFrames(ch <-chan frame.Output) (frames []frame.Output) {
	for len(ch) > 0 {
		frames = append(frames, <-ch)
	}
	return frames
}

func dragResize(
	t *testing.T,
	s *Session,
	ch <-chan frame.Output,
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
			replay := frame.Output{Data: append(keyframe[0].Data, late[0].Data...), Snapshot: true}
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
	ch <-chan frame.Output,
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

type orderModel struct {
	fakeModel
	events []string
	writes [][]byte
}

func (m *orderModel) Write(p []byte) {
	m.events = append(m.events, "write")
	m.writes = append(m.writes, bytes.Clone(p))
}

func (m *orderModel) OnForegroundReset() {
	m.events = append(m.events, "foreground-reset")
}

func TestPumpStep(t *testing.T) {
	t.Run("an OSC 7 path updates the working directory", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-osc7", 200)
		stopTimer(t, s)

		s.pumpStep([]byte("\x1b]7;file:///old/dir\x07\x1b]7;file:///new/dir\x07"))

		assert.Equal(t, "/new/dir", s.CWD())
	})

	t.Run("a model write panic is recovered and counted", func(t *testing.T) {
		panics := &panicSwitches{}
		panics.write.Store(true)
		s := newFakeBareSession(t, "sid-writepanic", screenOf(&fakeModel{panics: panics, cols: 80, rows: 24}))
		_, before := s.Health()

		require.NotPanics(t, func() { s.pumpStep([]byte("anything")) })

		_, after := s.Health()
		assert.Greater(t, after, before)
	})

	t.Run("the foreground sample runs after the chunk reaches the model", func(t *testing.T) {
		m := &orderModel{}
		s := newFakeBareSession(t, "sid-livepath", screenOf(m))
		var sampled bool
		s.sampleForegroundLocked = func() {
			sampled = true
			s.mutateModelLocked(s.model.OnForegroundReset)
		}
		s.lastEmitAt = time.Now().Add(time.Hour)
		stopTimer(t, s)
		chunk := []byte("hi \x1b[31mred\x1b[0m\xff\xfe tail\x1b[")

		s.pumpStep(chunk)

		require.NotEmpty(t, m.writes)
		assert.Equal(t, chunk, m.writes[0], "the model is fed the chunk verbatim")
		assert.True(t, sampled)
		assert.Equal(t, []string{"write", "foreground-reset"}, m.events)
	})

	t.Run("a burst inside one interval coalesces onto one frame", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-md-burst", 2000)
		pinned := time.Now()
		s.now = func() time.Time { return pinned }
		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)
		_, ok := waitFrame(t, ch)
		require.True(t, ok)
		s.mu.Lock()
		s.lastEmitAt = pinned.Add(time.Hour)
		s.mu.Unlock()

		const burstChunks = 50
		for i := 0; i < burstChunks; i++ {
			s.pumpStep([]byte(fmt.Sprintf("line%d\n", i)))
		}

		s.mu.Lock()
		armed := s.emitTimer != nil
		s.flushPendingEmitLocked()
		s.mu.Unlock()
		require.True(t, armed, "the burst must coalesce onto a trailing timer")
		f, ok := waitFrame(t, ch)
		require.True(t, ok)
		assert.Contains(t, string(f.Data), "line0")
		assert.Contains(t, string(f.Data), fmt.Sprintf("line%d", burstChunks-1))
		assert.Empty(t, ch, "the coalesced burst yields exactly one frame")
	})

	t.Run("a burst over a live pty delivers all output", func(t *testing.T) {
		s, err := New(newRealRenderer(), "sid-md-burst-live", "/bin/sh", t.TempDir(), "", testEnv(), 80, 24, 2000)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)
		quiesce(t, s, ch)

		require.NoError(t, s.Write([]byte("seq 1 200; printf '%s%s\\n' SEQ END\n")))

		assert.Contains(t, collectUntil(t, ch, "SEQEND"), "200")
	})

	t.Run("the trailing timer flushes the final state", func(t *testing.T) {
		s, err := New(newRealRenderer(), "sid-md-trail", "/bin/sh", t.TempDir(), "", testEnv(), 80, 24, 200)
		require.NoError(t, err)
		t.Cleanup(s.Kill)
		ch, err := s.Attach()
		require.NoError(t, err)
		defer s.Detach(ch)
		quiesce(t, s, ch)

		require.NoError(t, s.Write([]byte("echo TRAILING-EDGE-OK\n")))

		collectUntil(t, ch, "TRAILING-EDGE-OK")
	})
}

func TestBroadcast(t *testing.T) {
	t.Run("a client whose buffer is full is dropped and closed", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-overflow", 200)
		ch, err := s.Attach()
		require.NoError(t, err)
		drainFrames(ch)

		s.mu.Lock()
		for i := 0; i <= 2*cap(ch); i++ {
			s.hub.Broadcast(frame.Output{SessionID: s.id, Data: []byte("x")})
		}
		remaining := s.hub.Len()
		s.mu.Unlock()

		assert.Zero(t, remaining)
		drainUntilClosed(ch)
	})

	t.Run("a live client receives every frame once", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-fanout", 200)
		ch, err := s.Attach()
		require.NoError(t, err)
		drainFrames(ch)

		s.mu.Lock()
		s.hub.Broadcast(frame.Output{SessionID: s.id, Data: []byte("a")})
		s.mu.Unlock()

		f := <-ch
		assert.Equal(t, "a", string(f.Data))
		assert.Equal(t, "sid-fanout", f.SessionID)
	})
}

func handoffChunk(r int) []byte {
	return []byte{0xC0, 0xC1, byte(r >> 8), byte(r & 0xFF), 0xFE, 0xFF, byte(r >> 8), byte(r & 0xFF)}
}

func isStopped(stop <-chan struct{}) bool {
	select {
	case <-stop:
		return true
	default:
		return false
	}
}

func attachDrainDetach(s *Session) (
	received []byte,
	ok bool,
) {
	ch, err := s.Attach()
	if err != nil {
		return nil, false
	}
	defer s.Detach(ch)
	for len(ch) > 0 {
		f, open := <-ch
		if !open {
			break
		}
		received = append(received, f.Data...)
	}
	return received, true
}

func duplicatedChunks(
	received []byte,
	rounds int,
) (dups int64) {
	for r := 0; r < rounds; r++ {
		if bytes.Count(received, handoffChunk(r)) > 1 {
			dups++
		}
	}
	return dups
}

func duplicatesWhileAttaching(
	s *Session,
	stop <-chan struct{},
	rounds int,
) (dups int64) {
	for !isStopped(stop) {
		received, ok := attachDrainDetach(s)
		if !ok {
			return dups
		}
		dups += duplicatedChunks(received, rounds)
	}
	return dups
}

func TestPump_ReplayLiveHandoffNeverDuplicates(t *testing.T) {
	s, err := newTestSession(t, "sid-handoff", t.TempDir())
	require.NoError(t, err)
	t.Cleanup(s.Kill)

	const rounds = 100
	const numAttachers = 5
	var dupCount atomic.Int64
	var attachers sync.WaitGroup
	stop := make(chan struct{})
	for a := 0; a < numAttachers; a++ {
		attachers.Add(1)
		go func() {
			defer attachers.Done()
			dupCount.Add(duplicatesWhileAttaching(s, stop, rounds))
		}()
	}

	for r := 0; r < rounds; r++ {
		s.pumpStep(handoffChunk(r))
	}
	close(stop)
	attachers.Wait()

	assert.Zero(t, dupCount.Load(), "snapshot and live delivery both fired for the same data")
}
