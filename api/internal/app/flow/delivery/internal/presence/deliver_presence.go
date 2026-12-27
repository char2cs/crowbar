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
	announced  map[event.Name]func(target string)
}

func New(
	bus Bus,
	extensions Extensions,
) Presence {
	return &deliverPresence{
		bus:        bus,
		extensions: extensions,
		announced: map[event.Name]func(target string){
			event.SpaceOpened:  extensions.SpaceOpened,
			event.ThreadOpened: func(target string) { extensions.ThreadOpened(thread.ID(target)) },
			event.ThreadClosed: func(target string) { extensions.ThreadClosed(thread.ID(target)) },
		},
	}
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
	if announce, announced := p.announced[fact.Name]; announced {
		announce(fact.Target)
	}
	return nil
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
