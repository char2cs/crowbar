package snapshot

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Fanout struct {
	capacity int
	mu       sync.Mutex
	subs     map[<-chan FanoutEvent]chan FanoutEvent
}

func NewFanout(
	capacity int,
) *Fanout {
	return &Fanout{capacity: capacity, subs: map[<-chan FanoutEvent]chan FanoutEvent{}}
}

func (f *Fanout) Subscribe() (
	events <-chan FanoutEvent,
) {
	queue := make(chan FanoutEvent, f.capacity)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.subs[queue] = queue
	events = queue
	return events
}

func (f *Fanout) Unsubscribe(
	events <-chan FanoutEvent,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.drop(events)
}

func (f *Fanout) Announce(
	announcement Announcement,
) {
	f.deliver(FanoutEvent{Announcement: &announcement})
}

func (f *Fanout) Publish(
	threadID string,
	report thread.AliasModelTelemetry,
	revision int64,
) {
	f.deliver(FanoutEvent{Telemetry: &TelemetryUpdate{ThreadID: threadID, Report: &report, Revision: revision}})
}

func (f *Fanout) Retract(
	threadID string,
	revision int64,
) {
	f.deliver(FanoutEvent{Telemetry: &TelemetryUpdate{ThreadID: threadID, Revision: revision}})
}

func (f *Fanout) deliver(
	event FanoutEvent,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for key, events := range f.subs {
		select {
		case events <- event:
		default:
			f.drop(key)
		}
	}
}

func (f *Fanout) drop(
	key <-chan FanoutEvent,
) {
	events, ok := f.subs[key]
	if !ok {
		return
	}
	delete(f.subs, key)
	close(events)
}
