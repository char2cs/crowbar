package drop

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Session = interface {
	PutOperation(
		ctx context.Context,
		op operation.Operation,
	) error
	DropLegacy(
		ctx context.Context,
	) error
	Close() error
}
