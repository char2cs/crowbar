package entry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage"
)

type Store interface {
	Get(
		ctx context.Context,
		owner extension.ID,
		key string,
	) (
		storage.Entry,
		bool,
		error,
	)
	List(
		ctx context.Context,
		owner extension.ID,
		prefix string,
	) (
		[]string,
		error,
	)
	Set(
		ctx context.Context,
		owner extension.ID,
		key string,
		value []byte,
		ifRevision *uint64,
	) (
		uint64,
		error,
	)
	Delete(
		ctx context.Context,
		owner extension.ID,
		key string,
		ifRevision *uint64,
	) error
	Batch(
		ctx context.Context,
		owner extension.ID,
		ops []storage.Op,
	) error
	Purge(
		ctx context.Context,
		owner extension.ID,
	) error
}
