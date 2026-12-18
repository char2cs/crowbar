package delivery

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

const subscriber = "delivery"

type Delivery struct {
	bus     WatchBus
	files   WatchFiles
	spaces  WatchSpaces
	folders WatchFolders
	owners  WatchOwners

	reactions map[event.Name]func(ctx context.Context, fact event.Fact) error
}

func New(
	bus WatchBus,
	files WatchFiles,
	spaces WatchSpaces,
	folders WatchFolders,
	owners WatchOwners,
) (
	d *Delivery,
) {
	d = &Delivery{bus: bus, files: files, spaces: spaces, folders: folders, owners: owners}
	d.reactions = map[event.Name]func(ctx context.Context, fact event.Fact) error{
		event.FolderCreated:      d.syncFolder,
		event.FolderChanged:      d.syncFolder,
		event.FolderDeleted:      d.unwatchFolder,
		event.ExtensionActivated: d.syncOwner,
		event.ExtensionChanged:   d.syncOwner,
	}
	return d
}

func (d *Delivery) Start(
	ctx context.Context,
) error {
	if err := d.bus.Subscribe(ctx, subscriber, map[string]int64{}, d.handle); err != nil {
		return fmt.Errorf("delivery: subscribe: %w", err)
	}
	return d.syncAll(ctx, everyFolder)
}

func (d *Delivery) handle(
	ctx context.Context,
	fact event.Fact,
) error {
	react, known := d.reactions[fact.Name]
	if !known {
		return nil
	}
	return react(ctx, fact)
}

func (d *Delivery) unwatchFolder(
	_ context.Context,
	fact event.Fact,
) error {
	d.files.Unwatch(fact.Target)
	return nil
}

func (d *Delivery) syncFolder(
	ctx context.Context,
	fact event.Fact,
) error {
	live, err := d.spaces.List(ctx)
	if err != nil {
		return fmt.Errorf("delivery: list spaces: %w", err)
	}
	if !slices.ContainsFunc(live, func(held space.Space) bool { return held.ID == fact.Space }) {
		return nil
	}
	return d.syncSpace(ctx, fact.Space, folderID(fact.Target))
}

func (d *Delivery) syncOwner(
	ctx context.Context,
	fact event.Fact,
) error {
	return d.syncAll(ctx, ownedBy(fact.Target))
}
