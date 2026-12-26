package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
)

type BatchWriter interface {
	Batch(
		ctx context.Context,
		owner extension.ID,
		ops []storageop.StorageOp,
	) error
}
