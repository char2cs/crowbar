package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type BlobWriter interface {
	PutBlob(
		ctx context.Context,
		owner domain.ExtensionID,
		key string,
		data []byte,
	) error

	DeleteBlob(
		ctx context.Context,
		owner domain.ExtensionID,
		key string,
	) error
}
