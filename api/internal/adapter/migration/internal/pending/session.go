package pending

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Session interface {
	folder.Session
	PutOperation(ctx context.Context, op operation.Operation) error
}
