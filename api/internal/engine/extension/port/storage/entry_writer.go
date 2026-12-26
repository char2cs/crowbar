package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type EntryWriter interface {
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
}
