package session

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsNormalPTYClose(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "eof", err: io.EOF, want: true},
		{name: "closed file", err: os.ErrClosed, want: true},
		{name: "eio", err: syscall.EIO, want: true},
		{name: "wrapped eio", err: fmt.Errorf("pty: %w", syscall.EIO), want: true},
		{name: "other error", err: errors.New("unexpected error"), want: false},
		{name: "other errno", err: syscall.EPERM, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isNormalPTYClose(tt.err))
		})
	}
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
		s, err := New(realRenderer{}, "sid-md-burst-live", "/bin/sh", t.TempDir(), "", testEnv(), 80, 24, 2000)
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
		s, err := New(realRenderer{}, "sid-md-trail", "/bin/sh", t.TempDir(), "", testEnv(), 80, 24, 200)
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

func TestFanOutFrameLocked(t *testing.T) {
	t.Run("a client whose buffer is full is dropped and closed", func(t *testing.T) {
		s := newLiveBareSession(t, "sid-overflow", 200)
		ch, err := s.Attach()
		require.NoError(t, err)
		drainFrames(ch)

		s.mu.Lock()
		for i := 0; i <= clientSendBuf; i++ {
			s.fanOutFrameLocked(OutputFrame{SessionID: s.id, Data: []byte("x")})
		}
		remaining := len(s.clients)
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
		s.fanOutFrameLocked(OutputFrame{SessionID: s.id, Data: []byte("a")})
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
