package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type BlobReader interface {
	GetBlob(
		ctx context.Context,
		owner domain.ExtensionID,
		key string,
	) (
		data []byte,
		found bool,
		err error,
	)

	ListBlobs(
		ctx context.Context,
		owner domain.ExtensionID,
		prefix string,
	) (
		[]string,
		error,
	)
}
