package reading

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type Reader interface {
	List(ctx context.Context) ([]domainoperation.Operation, error)
	Replay(
		ctx context.Context,
		key string,
		kind domainoperation.Kind,
		subject fact.Subject,
	) (
		op domainoperation.Operation,
		found bool,
		err error,
	)
}
