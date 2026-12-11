package operation

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Reader interface {
	List(ctx context.Context) ([]domainoperation.Operation, error)
}
