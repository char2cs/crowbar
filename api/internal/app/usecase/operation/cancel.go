package operation

import (
	"context"
	"fmt"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func (u *usecase) Cancel(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	if err := requireID(id); err != nil {
		return domainoperation.Operation{}, err
	}
	op, err := u.settler.Cancel(ctx, id)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("usecase/operation: cancel %s: %w", id, err)
	}
	return op, nil
}
