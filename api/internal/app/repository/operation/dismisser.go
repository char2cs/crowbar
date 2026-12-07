package operation

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Dismisser interface {
	Dismiss(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
	DismissFailed(
		ctx context.Context,
		kind domainoperation.Kind,
		subject Subject,
	) error
}
