package subscription

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
)

type feedHub struct {
	capacity int
	mu       sync.Mutex
	byThread map[string]map[*feedSub]struct{}
}

func NewFeedHub(
	capacity int,
) (
	opening Opening,
	pushing Pushing,
) {
	impl := &feedHub{capacity: capacity, byThread: map[string]map[*feedSub]struct{}{}}
	return impl, impl
}

func RowFrame(
	row ledger.Row,
) frame.Frame {
	return frame.Frame{Type: frame.Row, Row: &row}
}

func DeltaFrame(
	delta session.FeedDelta,
) frame.Frame {
	return frame.Frame{Type: frame.Delta, Delta: &delta}
}

func (h *feedHub) Open(
	ctx context.Context,
	threadID string,
	since int64,
	attach func(emit func(frame.Frame) bool) error,
) (
	out <-chan frame.Frame,
) {
	sub := newFeedSub()
	h.mu.Lock()
	if h.byThread[threadID] == nil {
		h.byThread[threadID] = map[*feedSub]struct{}{}
	}
	h.byThread[threadID][sub] = struct{}{}
	h.mu.Unlock()
	frames := make(chan frame.Frame)
	go func() {
		defer close(frames)
		defer h.leave(threadID, sub)
		defer recoverPump(threadID)
		sub.pump(ctx, threadID, frames, since, attach)
	}()
	out = frames
	return out
}

func recoverPump(
	threadID string,
) {
	if recovered := recover(); recovered != nil {
		slog.Error("snapshot: feed pump panicked", "thread_id", threadID, "panic", recovered)
	}
}

func (h *feedHub) leave(
	threadID string,
	sub *feedSub,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.byThread[threadID], sub)
	if len(h.byThread[threadID]) == 0 {
		delete(h.byThread, threadID)
	}
}

func (h *feedHub) subs(
	threadID string,
) (
	subs []*feedSub,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	subs = make([]*feedSub, 0, len(h.byThread[threadID]))
	for sub := range h.byThread[threadID] {
		subs = append(subs, sub)
	}
	return subs
}

func (h *feedHub) Rows(
	threadID string,
	rows []ledger.Row,
) {
	for _, sub := range h.subs(threadID) {
		for _, row := range rows {
			sub.offer(RowFrame(row), h.capacity)
		}
	}
}

func (h *feedHub) Delta(
	threadID string,
	delta session.FeedDelta,
) {
	for _, sub := range h.subs(threadID) {
		sub.offer(DeltaFrame(delta), h.capacity)
	}
}

func (h *feedHub) Live(
	threadID string,
	live snapshot.Thread,
) {
	for _, sub := range h.subs(threadID) {
		sub.offer(frame.Frame{Type: frame.Live, Live: &live}, h.capacity)
	}
}
