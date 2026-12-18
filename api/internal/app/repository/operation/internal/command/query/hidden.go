package query

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func HiddenTargets(
	ctx context.Context,
	ops store.Operations,
) (
	hidden []fact.Subject,
	err error,
) {
	deletes, err := unfinishedWhere(ctx, ops, func(op domainoperation.Operation) bool {
		return op.Action != nil && op.Kind != domainoperation.ThreadCreate
	})
	if err != nil {
		return nil, err
	}
	for _, op := range deletes {
		hidden = append(hidden, fact.Subject{Space: op.Space, Folder: op.Folder})
	}
	return hidden, nil
}
