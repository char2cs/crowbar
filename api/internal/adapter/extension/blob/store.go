package blob

import (
	"context"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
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
	Check(
		key string,
		data []byte,
	) error
	Replace(
		ctx context.Context,
		owner extension.ID,
		changed []changeset.Blob,
		commit func(write func(tx *gorm.DB) error) error,
	) error
	Purge(
		ctx context.Context,
		owner extension.ID,
	) error
}
