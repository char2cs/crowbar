package telemetry

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Fanout interface {
	Subscribe() (
		events <-chan FanoutEvent,
	)
	Unsubscribe(
		events <-chan FanoutEvent,
	)
	Publish(
		threadID string,
		report thread.AliasModelTelemetry,
		revision int64,
	)
	Retract(
		threadID string,
		revision int64,
	)
}

type fanout struct {
	capacity int
	mu       sync.Mutex
	subs     map[<-chan FanoutEvent]chan FanoutEvent
}

func NewFanout(
	capacity int,
) Fanout {
	return &fanout{capacity: capacity, subs: map[<-chan FanoutEvent]chan FanoutEvent{}}
}

func (f *fanout) Subscribe() (
	events <-chan FanoutEvent,
) {
	queue := make(chan FanoutEvent, f.capacity)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.subs[queue] = queue
	events = queue
	return events
}

func (f *fanout) Unsubscribe(
	events <-chan FanoutEvent,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.drop(events)
}

func (f *fanout) Publish(
	threadID string,
	report thread.AliasModelTelemetry,
	revision int64,
) {
	f.deliver(FanoutEvent{Telemetry: &Update{ThreadID: threadID, Report: &report, Revision: revision}})
}

func (f *fanout) Retract(
	threadID string,
	revision int64,
) {
	f.deliver(FanoutEvent{Telemetry: &Update{ThreadID: threadID, Revision: revision}})
}

func (f *fanout) deliver(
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

func (f *fanout) drop(
	key <-chan FanoutEvent,
) {
	events, ok := f.subs[key]
	if !ok {
		return
	}
	delete(f.subs, key)
	close(events)
}
