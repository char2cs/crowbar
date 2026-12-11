package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func (u *usecase) Rename(
	ctx context.Context,
	id string,
	name string,
) (
	space.Space,
	error,
) {
	if err := requireID(id); err != nil {
		return space.Space{}, err
	}
	trimmed, err := requireName(name)
	if err != nil {
		return space.Space{}, err
	}
	renamed, err := u.editor.Rename(ctx, id, trimmed)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: rename %s: %w", id, err)
	}
	return renamed, nil
}
