package delivery

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/readonce"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func (d *Delivery) syncAll(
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

func (d *Delivery) syncSpace(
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

func (d *Delivery) apply(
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
	if err := d.files.Watch(held.Path, held.ID, globs, patterns); err != nil {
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

func folderID(
	id string,
) func(held domainfolder.Folder) bool {
	return func(held domainfolder.Folder) bool {
		return held.ID == id
	}
}
