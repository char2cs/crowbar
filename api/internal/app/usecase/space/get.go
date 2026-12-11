package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func (u *usecase) Get(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	if err := requireID(id); err != nil {
		return space.Space{}, err
	}
	found, err := u.reader.Get(ctx, id)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: get %s: %w", id, err)
	}
	return found, nil
}
