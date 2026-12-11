package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func (u *usecase) SetImage(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	if err := requireID(id); err != nil {
		return space.Space{}, err
	}
	changed, err := u.icons.SetImage(ctx, id)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: set image %s: %w", id, err)
	}
	return changed, nil
}

func (u *usecase) SetEmoji(
	ctx context.Context,
	id string,
	emoji string,
) (
	space.Space,
	error,
) {
	if err := requireID(id); err != nil {
		return space.Space{}, err
	}
	changed, err := u.icons.SetEmoji(ctx, id, emoji)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: set emoji %s: %w", id, err)
	}
	return changed, nil
}

func (u *usecase) ClearIcon(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	if err := requireID(id); err != nil {
		return space.Space{}, err
	}
	changed, err := u.icons.ClearIcon(ctx, id)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: clear icon %s: %w", id, err)
	}
	return changed, nil
}
