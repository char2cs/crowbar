package snapshot

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type feedHub struct {
	capacity int
	mu       sync.Mutex
	byThread map[string]map[*feedSub]struct{}
}

func newFeedHub(
	capacity int,
) *feedHub {
	return &feedHub{capacity: capacity, byThread: map[string]map[*feedSub]struct{}{}}
}

func rowFrame(
	row transcript.AliasLedgerRow,
) Frame {
	return Frame{Type: FrameRow, Row: &row}
}

func deltaFrame(
	delta transcript.AliasLedgerFeedDelta,
) Frame {
	return Frame{Type: FrameDelta, Delta: &delta}
}

func (h *feedHub) open(
	ctx context.Context,
	threadID string,
	since int64,
	attach func(emit func(Frame) bool) error,
) (
	out <-chan Frame,
) {
	sub := newFeedSub()
	h.mu.Lock()
	if h.byThread[threadID] == nil {
		h.byThread[threadID] = map[*feedSub]struct{}{}
	}
	h.byThread[threadID][sub] = struct{}{}
	h.mu.Unlock()
	frames := make(chan Frame)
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

func (h *feedHub) rows(
	threadID string,
	rows []transcript.AliasLedgerRow,
) {
	for _, sub := range h.subs(threadID) {
		for _, row := range rows {
			sub.offer(rowFrame(row), h.capacity)
		}
	}
}

func (h *feedHub) delta(
	threadID string,
	delta transcript.AliasLedgerFeedDelta,
) {
	for _, sub := range h.subs(threadID) {
		sub.offer(deltaFrame(delta), h.capacity)
	}
}

func (h *feedHub) live(
	threadID string,
	live Thread,
) {
	for _, sub := range h.subs(threadID) {
		sub.offer(Frame{Type: FrameLive, Live: &live}, h.capacity)
	}
}

func (h *feedHub) deleted(
	threadID string,
) {
	for _, sub := range h.subs(threadID) {
		sub.finish(FrameDeleted)
	}
}
