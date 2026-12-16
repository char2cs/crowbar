package delivery

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const (
	rosterSubscriber = "delivery-roster"
	subscriberPrefix = "delivery/"
)

type DeliverRelay struct {
	bus        DeliverBus
	roster     DeliverRoster
	extensions DeliverExtensions
	spaces     DeliverSpaces
	folders    DeliverFolders

	mu      sync.Mutex
	running map[domain.ExtensionID]context.CancelFunc
}

func NewDeliverRelay(
	bus DeliverBus,
	roster DeliverRoster,
	extensions DeliverExtensions,
	spaces DeliverSpaces,
	folders DeliverFolders,
) *DeliverRelay {
	return &DeliverRelay{
		bus:        bus,
		roster:     roster,
		extensions: extensions,
		spaces:     spaces,
		folders:    folders,
		running:    map[domain.ExtensionID]context.CancelFunc{},
	}
}

func (r *DeliverRelay) Start(
	ctx context.Context,
) error {
	if err := r.bus.Subscribe(ctx, rosterSubscriber, map[string]int64{}, r.onLifecycle); err != nil {
		return fmt.Errorf("delivery: subscribe roster: %w", err)
	}
	return r.sync(ctx)
}

func (r *DeliverRelay) onLifecycle(
	ctx context.Context,
	fact event.Fact,
) error {
	if fact.Name != event.ExtensionActivated && fact.Name != event.ExtensionChanged {
		return nil
	}
	return r.sync(ctx)
}

func (r *DeliverRelay) sync(
	ctx context.Context,
) error {
	wanted := r.roster.Subscribing()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopUnwanted(wanted)
	var failures []error
	for _, id := range wanted {
		failures = append(failures, r.ensure(ctx, id))
	}
	return errors.Join(failures...)
}

func (r *DeliverRelay) stopUnwanted(
	wanted []domain.ExtensionID,
) {
	for id, cancel := range r.running {
		if slices.Contains(wanted, id) {
			continue
		}
		cancel()
		delete(r.running, id)
	}
}

func (r *DeliverRelay) ensure(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if _, held := r.running[id]; held {
		return nil
	}
	subCtx, cancel := context.WithCancel(ctx)
	if err := r.bus.Subscribe(subCtx, subscriberPrefix+id.String(), map[string]int64{}, r.handler(id)); err != nil {
		cancel()
		return fmt.Errorf("delivery: subscribe %s: %w", id, err)
	}
	r.running[id] = cancel
	return nil
}
