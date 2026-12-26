package relay

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery/internal/relay/port"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const (
	rosterSubscriber = "delivery-roster"
	subscriberPrefix = "delivery/"
)

type deliverRelay struct {
	bus        port.DeliverBus
	roster     port.DeliverRoster
	extensions port.DeliverExtensions
	spaces     port.DeliverSpaces
	folders    port.DeliverFolders
	threads    port.DeliverThreads
	exists     func(path string) (bool, error)

	mu      sync.Mutex
	running map[extension.ID]context.CancelFunc
}

func New(
	bus port.DeliverBus,
	roster port.DeliverRoster,
	extensions port.DeliverExtensions,
	spaces port.DeliverSpaces,
	folders port.DeliverFolders,
	threads port.DeliverThreads,
	exists func(path string) (bool, error),
) Relay {
	return &deliverRelay{
		bus:        bus,
		roster:     roster,
		extensions: extensions,
		spaces:     spaces,
		folders:    folders,
		threads:    threads,
		exists:     exists,
		running:    map[extension.ID]context.CancelFunc{},
	}
}

func (r *deliverRelay) Start(
	ctx context.Context,
) error {
	if err := r.bus.Follow(ctx, rosterSubscriber, r.onLifecycle); err != nil {
		return fmt.Errorf("delivery: subscribe roster: %w", err)
	}
	return r.sync(ctx)
}

func (r *deliverRelay) onLifecycle(
	ctx context.Context,
	fact event.Fact,
) error {
	if fact.Name != event.ExtensionActivated && fact.Name != event.ExtensionChanged {
		return nil
	}
	return r.sync(ctx)
}

func (r *deliverRelay) sync(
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

func (r *deliverRelay) stopUnwanted(
	wanted []extension.ID,
) {
	for id, cancel := range r.running {
		if slices.Contains(wanted, id) {
			continue
		}
		cancel()
		delete(r.running, id)
	}
}

func (r *deliverRelay) ensure(
	ctx context.Context,
	id extension.ID,
) error {
	if _, held := r.running[id]; held {
		return nil
	}
	subCtx, cancel := context.WithCancel(ctx)
	if err := r.bus.Follow(subCtx, subscriberPrefix+id.String(), r.handler(id)); err != nil {
		cancel()
		return fmt.Errorf("delivery: subscribe %s: %w", id, err)
	}
	r.running[id] = cancel
	return nil
}
