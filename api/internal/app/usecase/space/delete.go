package space

import (
	"context"
	"fmt"
)

func (u *usecase) Delete(
	ctx context.Context,
	id string,
) error {
	if err := requireID(id); err != nil {
		return err
	}
	if err := u.deleter.Delete(ctx, id); err != nil {
		return fmt.Errorf("usecase/space: delete %s: %w", id, err)
	}
	return nil
}
