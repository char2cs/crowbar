package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type BlobReader interface {
	GetBlob(
		ctx context.Context,
		owner extension.ID,
		key string,
	) (
		data []byte,
		found bool,
		err error,
	)

	ListBlobs(
		ctx context.Context,
		owner extension.ID,
		prefix string,
	) (
		[]string,
		error,
	)
}
