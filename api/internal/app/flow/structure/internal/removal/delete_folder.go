package removal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
)

func (d *deletion) Folder(
	ctx context.Context,
	req request.Delete,
) error {
	return d.recorded(ctx, folderSpec(req), func() error {
		return d.folder(ctx, req.Space, req.ID)
	})
}

func (d *deletion) folder(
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
		if _, err := d.remover.Delete(ctx, thread); err != nil {
			return fmt.Errorf("structure: delete folder %s: pending thread %s: %w", id, thread, err)
		}
	}
	if _, err := d.folders.Delete(ctx, space, id, port.GuardIdle(port.None)); err != nil {
		return fmt.Errorf("structure: delete folder %s: %w", id, err)
	}
	return nil
}
