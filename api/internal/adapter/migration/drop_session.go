package migration

import (
	"context"
	"io"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type DropSession interface {
	PutOperation(ctx context.Context, op operation.Operation) error
	DropLegacy(ctx context.Context) error
	io.Closer
}
