package schedule

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
)

type Timers interface {
	Register(extension domain.ExtensionID, entries []Entry) error
	Unregister(extension domain.ExtensionID)
	Open(space string)
	Close(space string)
	Run(ctx context.Context)
}

func New(
	clock clock.Clock,
	dispatcher Dispatcher,
) Timers {
	return &wheel{
		clock:      clock,
		dispatcher: dispatcher,
		changed:    make(chan struct{}, 1),
		entries:    map[domain.ExtensionID][]Entry{},
		open:       map[string]struct{}{},
		due:        map[dueKey]time.Time{},
	}
}

type Entry struct {
	ID    string
	Every time.Duration
}

type Tick struct {
	Extension domain.ExtensionID
	Event     string
	SpaceID   string
}
