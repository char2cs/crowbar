package snapshot

import (
	"context"
	"errors"
	"log/slog"
	"sync"
)

var errEnded = errors.New("snapshot: feed ended while attaching")

type feedSub struct {
	wake    chan struct{}
	mu      sync.Mutex
	queue   []Frame
	holding bool
	end     FrameType
}

func newFeedSub() *feedSub {
	return &feedSub{wake: make(chan struct{}, 1)}
}

func (s *feedSub) offer(
	frame Frame,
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
		s.end = FrameResync
		return
	}
	s.queue = append(s.queue, frame)
}

func (s *feedSub) finish(
	end FrameType,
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
	frame Frame,
	end FrameType,
	ok bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queue) == 0 {
		return Frame{}, s.end, false
	}
	frame = s.queue[0]
	s.queue, s.holding = s.queue[1:], true
	return frame, "", true
}

func (s *feedSub) sent() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.holding = false
}

func (s *feedSub) pump(
	ctx context.Context,
	threadID string,
	out chan<- Frame,
	since int64,
	attach func(emit func(Frame) bool) error,
) {
	w := &feedWriter{out: out, last: since}
	emit := func(frame Frame) bool { return w.emit(ctx, frame) }
	if err := attach(emit); err != nil {
		attachFailed := !errors.Is(err, errEnded) && ctx.Err() == nil
		if attachFailed {
			slog.Warn("snapshot: feed attach", "thread_id", threadID, "err", err)
			emit(Frame{Type: FrameFailed})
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
	frame, end, ok := s.next()
	switch {
	case ok:
		stale := frame.Row != nil && frame.Row.Seq <= w.last
		delivered := stale || w.emit(ctx, frame)
		s.sent()
		return delivered
	case end == FrameResync:
		w.emit(ctx, Frame{Type: FrameResync, Seq: w.last})
		return false
	case end != "":
		w.emit(ctx, Frame{Type: end})
		return false
	}
	select {
	case <-s.wake:
		return true
	case <-ctx.Done():
		return false
	}
}
