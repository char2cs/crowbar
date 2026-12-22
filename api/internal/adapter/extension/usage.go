package extension

import (
	"context"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/extension/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/extension/entry"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Usage interface {
	Used(
		ctx context.Context,
		owner extension.ID,
	) (
		uint64,
		error,
	)
}

func NewUsage(
	db *gorm.DB,
) Usage {
	return blob.NewUsage(db, entry.Sum(db))
}
