package hub

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
)

var ErrEnded = errors.New("snapshot: feed ended while attaching")

type feedSub struct {
	wake    chan struct{}
	mu      sync.Mutex
	queue   []frame.Frame
	holding bool
	end     frame.Type
}

func newFeedSub() *feedSub {
	return &feedSub{wake: make(chan struct{}, 1)}
}

func (s *feedSub) offer(
	frameValue frame.Frame,
	capacity int,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.end != "" {
		return
	}
	defer s.notify()
	unread := len(s.queue)
	if s.holding {
		unread++
	}
	if unread >= capacity {
		s.end = frame.Resync
		return
	}
	s.queue = append(s.queue, frameValue)
}

func (s *feedSub) finish(
	end frame.Type,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.end == "" {
		s.end = end
	}
	s.notify()
}

func (s *feedSub) notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *feedSub) next() (
	frameValue frame.Frame,
	end frame.Type,
	ok bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queue) == 0 {
		return frame.Frame{}, s.end, false
	}
	frameValue = s.queue[0]
	s.queue, s.holding = s.queue[1:], true
	return frameValue, "", true
}

func (s *feedSub) sent() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.holding = false
}

func (s *feedSub) pump(
	ctx context.Context,
	threadID string,
	out chan<- frame.Frame,
	since int64,
	attach func(emit func(frame.Frame) bool) error,
) {
	w := &feedWriter{out: out, last: since}
	emit := func(frame frame.Frame) bool { return w.emit(ctx, frame) }
	if err := attach(emit); err != nil {
		attachFailed := !errors.Is(err, ErrEnded) && ctx.Err() == nil
		if attachFailed {
			slog.Warn("snapshot: feed attach", "thread_id", threadID, "err", err)
			emit(frame.Frame{Type: frame.Failed})
		}
		return
	}
	for s.step(ctx, w) {
	}
}

func (s *feedSub) step(
	ctx context.Context,
	w *feedWriter,
) bool {
	frameValue, end, ok := s.next()
	switch {
	case ok:
		stale := frameValue.Row != nil && frameValue.Row.Seq <= w.last
		delivered := stale || w.emit(ctx, frameValue)
		s.sent()
		return delivered
	case end == frame.Resync:
		w.emit(ctx, frame.Frame{Type: frame.Resync, Seq: w.last})
		return false
	case end != "":
		w.emit(ctx, frame.Frame{Type: end})
		return false
	}
	select {
	case <-s.wake:
		return true
	case <-ctx.Done():
		return false
	}
}
