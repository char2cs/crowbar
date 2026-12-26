package dismissal

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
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
		subject fact.Subject,
	) error
}
