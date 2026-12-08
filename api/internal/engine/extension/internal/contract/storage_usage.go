package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type StorageUsage interface {
	Used(
		ctx context.Context,
		owner domain.ExtensionID,
	) (
		bytes uint64,
		err error,
	)
}
