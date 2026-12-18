package newthread

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type StartReader interface {
	Open(
		ctx context.Context,
		kind domainoperation.Kind,
		space string,
	) (
		[]domainoperation.Operation,
		error,
	)
}
