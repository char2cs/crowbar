package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func (u *usecase) Reorder(
	ctx context.Context,
	id string,
	order int,
) (
	space.Space,
	error,
) {
	if err := requireID(id); err != nil {
		return space.Space{}, err
	}
	moved, err := u.editor.Reorder(ctx, id, order)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: reorder %s: %w", id, err)
	}
	return moved, nil
}
