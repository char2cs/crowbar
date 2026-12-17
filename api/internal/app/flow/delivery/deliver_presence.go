package delivery

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const presenceSubscriber = "delivery-presence"

type PresenceBus interface {
	Head(
		ctx context.Context,
	) (
		heads domain.ReadCursor,
		err error,
	)
	Subscribe(
		ctx context.Context,
		subscriber string,
		from map[string]int64,
		handler func(ctx context.Context, fact event.Fact) error,
	) error
}

type PresenceExtensions interface {
	SpaceOpened(
		spaceID string,
	)
	SpaceClosed(
		ctx context.Context,
		spaceID string,
	) error
}

type DeliverPresence struct {
	bus        PresenceBus
	extensions PresenceExtensions
}

func NewDeliverPresence(
	bus PresenceBus,
	extensions PresenceExtensions,
) *DeliverPresence {
	return &DeliverPresence{bus: bus, extensions: extensions}
}

func (p *DeliverPresence) Start(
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

func (p *DeliverPresence) handle(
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
