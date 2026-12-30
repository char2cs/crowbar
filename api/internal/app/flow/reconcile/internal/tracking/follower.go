package tracking

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking/port"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

const subscriber = "reconcile"

type follower struct {
	bus         port.Bus
	expiry      port.LapseExpiry
	detachment  port.PathDetachment
	deletion    port.ThreadDeletion
	decorations port.RemovedDecorations
	terminals   port.RemovedTerminals
	working     threadview.Working

	reactions map[event.Name]func(ctx context.Context, fact event.Fact) error
}

func New(
	bus port.Bus,
	expiry port.LapseExpiry,
	detachment port.PathDetachment,
	deletion port.ThreadDeletion,
	decorations port.RemovedDecorations,
	terminals port.RemovedTerminals,
	working threadview.Working,
) Reconcile {
	return newFollower(bus, expiry, detachment, deletion, decorations, terminals, working)
}

func newFollower(
	bus port.Bus,
	expiry port.LapseExpiry,
	detachment port.PathDetachment,
	deletion port.ThreadDeletion,
	decorations port.RemovedDecorations,
	terminals port.RemovedTerminals,
	working threadview.Working,
) (
	r *follower,
) {
	r = &follower{
		bus:         bus,
		expiry:      expiry,
		detachment:  detachment,
		deletion:    deletion,
		decorations: decorations,
		terminals:   terminals,
		working:     working,
	}
	r.reactions = map[event.Name]func(ctx context.Context, fact event.Fact) error{
		event.OperationLapsed:  r.applyStop,
		event.OperationChanged: r.applyStop,
		event.FsChanged:        r.detachWhenGone,
		event.ThreadDeleted:    r.settleDeletedThread,
		event.FolderDeleted:    r.settleRemovedFolder,
		event.SpaceClosed:      r.settleClosedSpace,
		event.SpaceDeleted:     r.settleDeletedSpace,
	}
	return r
}

func (r *follower) Start(
	ctx context.Context,
) error {
	if err := r.bus.Follow(ctx, subscriber, r.handle); err != nil {
		return fmt.Errorf("reconcile: subscribe: %w", err)
	}
	return nil
}

func (r *follower) handle(
	ctx context.Context,
	fact event.Fact,
) error {
	react, known := r.reactions[fact.Name]
	if !known {
		return nil
	}
	return react(ctx, fact)
}
