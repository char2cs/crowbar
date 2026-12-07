package command

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func HoldingFolder(
	ctx context.Context,
	ops store.Operations,
	folder string,
) (
	holder *domainoperation.Operation,
	err error,
) {
	all, err := ops.All(ctx)
	if err != nil {
		return nil, err
	}
	at := slices.IndexFunc(all, func(op domainoperation.Operation) bool {
		return op.Folder == folder && op.State.Open()
	})
	if at < 0 {
		return nil, nil
	}
	return &all[at], nil
}
