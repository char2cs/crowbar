package blob

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Store interface {
	GetBlob(
		ctx context.Context,
		owner extension.ID,
		key string,
	) (
		[]byte,
		bool,
		error,
	)
	ListBlobs(
		ctx context.Context,
		owner extension.ID,
		prefix string,
	) (
		[]string,
		error,
	)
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
	Purge(
		ctx context.Context,
		owner extension.ID,
	) error
}
