package structure

import (
	"context"
	"fmt"
)

func (d *Delete) Folder(
	ctx context.Context,
	space string,
	id string,
) error {
	held, err := d.folders.Tree(ctx, space)
	if err != nil {
		return fmt.Errorf("structure: delete folder %s: tree: %w", id, err)
	}
	stored, found := held.Tree.Folder(id)
	if found && !stored.Owner().IsUser() {
		return fmt.Errorf("structure: delete folder %s: %w", id, ErrOwnedFolder)
	}
	pending, err := d.guard(ctx, held.Tree, id)
	if err != nil {
		return fmt.Errorf("structure: delete folder %s: %w", id, err)
	}
	for _, thread := range pending {
		if _, err := d.threads.Delete(ctx, thread); err != nil {
			return fmt.Errorf("structure: delete folder %s: pending thread %s: %w", id, thread, err)
		}
	}
	if _, err := d.folders.Delete(ctx, space, id, guardIdle(none)); err != nil {
		return fmt.Errorf("structure: delete folder %s: %w", id, err)
	}
	return nil
}
