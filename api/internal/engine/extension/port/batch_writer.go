package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
)

type BatchWriter interface {
	Batch(
		ctx context.Context,
		owner domain.ExtensionID,
		ops []storageop.StorageOp,
	) error
}
