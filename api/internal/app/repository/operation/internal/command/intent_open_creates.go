package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func OpenCreates(
	ctx context.Context,
	ops store.Operations,
) (
	ids []string,
	err error,
) {
	all, err := ops.All(ctx)
	if err != nil {
		return nil, err
	}
	for _, op := range all {
		if op.Kind == domainoperation.ThreadCreate && op.State.Open() {
			ids = append(ids, op.ID)
		}
	}
	return ids, nil
}
