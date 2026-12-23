package delivery

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery/internal/watcher"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type watch struct {
	bus     watcher.Bus
	files   watcher.Files
	spaces  watcher.Spaces
	folders watcher.Folders
	owners  watcher.Owners

	reactions map[event.Name]func(ctx context.Context, fact event.Fact) error
}

func newWatch(
	bus watcher.Bus,
	files watcher.Files,
	spaces watcher.Spaces,
	folders watcher.Folders,
	owners watcher.Owners,
) (
	d *watch,
) {
	d = &watch{bus: bus, files: files, spaces: spaces, folders: folders, owners: owners}
	d.reactions = map[event.Name]func(ctx context.Context, fact event.Fact) error{
		event.FolderCreated:      d.syncFolder,
		event.FolderChanged:      d.syncFolder,
		event.FolderDeleted:      d.unwatchFolder,
		event.ExtensionActivated: d.syncOwner,
		event.ExtensionChanged:   d.syncOwner,
	}
	return d
}

func (d *watch) Start(
	ctx context.Context,
) error {
	if err := d.bus.Follow(ctx, subscriber, d.handle); err != nil {
		return fmt.Errorf("delivery: subscribe: %w", err)
	}
	return d.syncAll(ctx, everyFolder)
}

func (d *watch) handle(
	ctx context.Context,
	fact event.Fact,
) error {
	react, known := d.reactions[fact.Name]
	if !known {
		return nil
	}
	return react(ctx, fact)
}

func (d *watch) unwatchFolder(
	_ context.Context,
	fact event.Fact,
) error {
	d.files.Unwatch(fact.Target)
	return nil
}

func (d *watch) syncFolder(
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
	return d.syncOne(ctx, fact.Space, fact.Target)
}

func (d *watch) syncOne(
	ctx context.Context,
	spaceID string,
	id string,
) error {
	held, found, err := d.folders.Folder(ctx, spaceID, id)
	if err != nil {
		return fmt.Errorf("delivery: read folder %s: %w", id, err)
	}
	if !found {
		return nil
	}
	patterns, err := d.folders.IgnorePatternsOf(ctx, id)
	if err != nil {
		return fmt.Errorf("delivery: read ignore patterns of %s: %w", id, err)
	}
	return d.apply(held, patterns)
}

func (d *watch) syncOwner(
	ctx context.Context,
	fact event.Fact,
) error {
	return d.syncAll(ctx, ownedBy(fact.Target))
}

func (d *watch) syncAll(
	ctx context.Context,
	chosen func(held domainfolder.Folder) bool,
) error {
	spaces, err := d.spaces.List(ctx)
	if err != nil {
		return fmt.Errorf("delivery: list spaces: %w", err)
	}
	var failures []error
	for _, held := range spaces {
		failures = append(failures, d.syncSpace(ctx, held.ID, chosen))
	}
	return errors.Join(failures...)
}

func (d *watch) syncSpace(
	ctx context.Context,
	spaceID string,
	chosen func(held domainfolder.Folder) bool,
) error {
	ctx, end := readonce.Begin(ctx)
	defer end()
	snapshot, err := d.folders.Tree(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("delivery: read tree of %s: %w", spaceID, err)
	}
	if len(snapshot.Tree.Folders()) == 0 {
		return nil
	}
	patterns, err := d.folders.IgnorePatterns(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("delivery: read ignore patterns of %s: %w", spaceID, err)
	}
	var failures []error
	for _, held := range snapshot.Tree.Folders() {
		if chosen(held) {
			failures = append(failures, d.apply(held, patterns[held.ID]))
		}
	}
	return errors.Join(failures...)
}

func (d *watch) apply(
	held domainfolder.Folder,
	patterns []string,
) error {
	if held.Owner().IsUser() {
		return nil
	}
	globs, subscribed := d.owners.WatchIgnore(held.Owner().String())
	if !subscribed || !watchable(held) {
		d.files.Unwatch(held.ID)
		return nil
	}
	if err := d.files.WatchFolder(held.Path, held.ID, globs, patterns); err != nil {
		return fmt.Errorf("delivery: watch folder %s: %w", held.ID, err)
	}
	return nil
}

func watchable(
	held domainfolder.Folder,
) bool {
	return !held.Detached && held.Path != ""
}

func everyFolder(
	_ domainfolder.Folder,
) bool {
	return true
}

func ownedBy(
	owner string,
) func(held domainfolder.Folder) bool {
	return func(held domainfolder.Folder) bool {
		return held.Owner().String() == owner
	}
}
