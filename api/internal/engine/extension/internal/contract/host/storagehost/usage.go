package storagehost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Usage interface {
	Used(
		ctx context.Context,
		owner domain.ExtensionID,
	) (
		bytes uint64,
		err error,
	)
}
