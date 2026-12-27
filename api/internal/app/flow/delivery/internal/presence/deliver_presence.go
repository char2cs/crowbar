package presence

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	if fact.Name == event.SpaceClosed {
		return p.closeSpace(ctx, fact.Target)
	}
	p.announce(fact)
	return nil
}

func (p *deliverPresence) announce(
	fact event.Fact,
) {
	if fact.Name == event.SpaceOpened {
		p.extensions.SpaceOpened(fact.Target)
	}
	if fact.Name == event.ThreadOpened {
		p.extensions.ThreadOpened(thread.ID(fact.Target))
	}
	if fact.Name == event.ThreadClosed {
		p.extensions.ThreadClosed(thread.ID(fact.Target))
	}
}

func (p *deliverPresence) closeSpace(
	ctx context.Context,
	spaceID string,
) error {
	if err := p.extensions.SpaceClosed(ctx, spaceID); err != nil {
		return fmt.Errorf("delivery: space %s closed: %w", spaceID, err)
	}
	return nil
}
