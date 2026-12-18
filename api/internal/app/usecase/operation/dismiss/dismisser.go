package dismiss

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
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
		subject fact.Subject,
	) error
}
