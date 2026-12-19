package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type BlobWriter interface {
	PutBlob(
		ctx context.Context,
		owner extension.ID,
		key string,
		data []byte,
	) error

	DeleteBlob(
		ctx context.Context,
		owner extension.ID,
		key string,
	) error
}
