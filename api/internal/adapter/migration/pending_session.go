package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type PendingSession interface {
	FolderSession
	PutOperation(ctx context.Context, op operation.Operation) error
}
