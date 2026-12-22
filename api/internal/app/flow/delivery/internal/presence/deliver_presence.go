package presence

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const presenceSubscriber = "delivery-presence"

type deliverPresence struct {
	bus        Bus
	extensions Extensions
}

func New(
	bus Bus,
	extensions Extensions,
) Presence {
	return &deliverPresence{bus: bus, extensions: extensions}
}

func (p *deliverPresence) Start(
	ctx context.Context,
) error {
	heads, err := p.bus.Head(ctx)
	if err != nil {
		return fmt.Errorf("delivery: presence head: %w", err)
	}
	if err := p.bus.Subscribe(ctx, presenceSubscriber, heads, p.handle); err != nil {
		return fmt.Errorf("delivery: subscribe presence: %w", err)
	}
	return nil
}

func (p *deliverPresence) handle(
	ctx context.Context,
	fact event.Fact,
) error {
	switch fact.Name {
	case event.SpaceOpened:
		p.extensions.SpaceOpened(fact.Target)
	case event.SpaceClosed:
		if err := p.extensions.SpaceClosed(ctx, fact.Target); err != nil {
			return fmt.Errorf("delivery: space %s closed: %w", fact.Target, err)
		}
	}
	return nil
}
