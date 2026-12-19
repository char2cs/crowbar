package buffer

import (
	"log/slog"
	"regexp"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/logring/stream"
)

type Buffer struct {
	mu          sync.Mutex
	records     []stream.Record
	seq         uint64
	subscribers map[*subscriber]struct{}
	redact      *regexp.Regexp
}

func (r *Buffer) Wrap(
	next slog.Handler,
) slog.Handler {
	return &handler{next: next, ring: r}
}

func (r *Buffer) Stream(
	since uint64,
	level slog.Level,
) stream.Stream {
	r.mu.Lock()
	defer r.mu.Unlock()

	reset := since > r.seq
	if reset {
		since = 0
	}
	sub := newSubscriber(level)
	r.subscribers[sub] = struct{}{}
	open := &openStream{ring: r, subscriber: sub, replay: r.replay(since, level), seq: r.seq, reset: reset}
	return stream.Stream{Backlog: open, Follow: open}
}

func (r *Buffer) replay(
	since uint64,
	level slog.Level,
) (
	replay []stream.Record,
) {
	limit := uint64(capacity)
	if since == 0 {
		limit = replayLast
	}
	for seq := max(since+1, r.seq-min(r.seq, limit)+1); seq <= r.seq; seq++ {
		replay = r.appendAtLevel(replay, seq, level)
	}
	return replay
}

func (r *Buffer) appendAtLevel(
	replay []stream.Record,
	seq uint64,
	level slog.Level,
) []stream.Record {
	rec := r.records[seq%capacity]
	if rec.Severity < level {
		return replay
	}
	return append(replay, rec)
}

func (r *Buffer) append(
	rec stream.Record,
) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.seq++
	rec.Seq = r.seq
	r.records[rec.Seq%capacity] = rec
	for sub := range r.subscribers {
		r.deliver(sub, rec)
	}
}

func (r *Buffer) deliver(
	sub *subscriber,
	rec stream.Record,
) {
	if !sub.wants(rec) {
		return
	}
	if !sub.offer(rec) {
		r.remove(sub)
	}
}

func (r *Buffer) unsubscribe(
	sub *subscriber,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.remove(sub)
}

func (r *Buffer) remove(
	sub *subscriber,
) {
	if _, subscribed := r.subscribers[sub]; !subscribed {
		return
	}
	delete(r.subscribers, sub)
	close(sub.records)
}

func New() *Buffer {
	return &Buffer{
		records:     make([]stream.Record, capacity),
		subscribers: make(map[*subscriber]struct{}),
		redact:      regexp.MustCompile(sensitiveKey),
	}
}
