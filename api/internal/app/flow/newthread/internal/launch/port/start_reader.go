package port

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type StartReader interface {
	Get(
		ctx context.Context,
		id string,
	) (
		*domainoperation.Operation,
		error,
	)
	Open(
		ctx context.Context,
		kind domainoperation.Kind,
		space string,
	) (
		[]domainoperation.Operation,
		error,
	)
}
