package operation

import (
	"context"

	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Reader interface {
	List(ctx context.Context) ([]domainoperation.Operation, error)
	Replay(
		ctx context.Context,
		key string,
		kind domainoperation.Kind,
		subject repooperation.Subject,
	) (
		op domainoperation.Operation,
		found bool,
		err error,
	)
}
