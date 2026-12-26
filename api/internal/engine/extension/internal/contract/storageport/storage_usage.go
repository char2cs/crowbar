package storageport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type StorageUsage interface {
	Used(
		ctx context.Context,
		owner extension.ID,
	) (
		bytes uint64,
		err error,
	)
}
