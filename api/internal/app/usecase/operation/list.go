package operation

import (
	"context"
	"fmt"
	"slices"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func (u *usecase) List(
	ctx context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	ops, err := u.reader.Snapshot(ctx)
	if err != nil {
		return nil, fmt.Errorf("usecase/operation: list: %w", err)
	}
	slices.SortStableFunc(ops, byUpdate)
	return ops, nil
}

func byUpdate(
	a domainoperation.Operation,
	b domainoperation.Operation,
) int {
	return a.UpdatedAt.Compare(b.UpdatedAt)
}
