package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ExportMigrateStorage interface {
	Transact(
		ctx context.Context,
		extension domain.ExtensionID,
		run func(ctx context.Context) error,
	) error
}
