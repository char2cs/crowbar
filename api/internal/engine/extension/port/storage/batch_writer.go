package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type BatchWriter interface {
	Batch(
		ctx context.Context,
		owner domain.ExtensionID,
		ops []model.StorageOp,
	) error
}
