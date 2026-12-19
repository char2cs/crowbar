package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type EntryWriter interface {
	Set(
		ctx context.Context,
		owner domain.ExtensionID,
		key string,
		value []byte,
		ifRevision *uint64,
	) (
		uint64,
		error,
	)

	Delete(
		ctx context.Context,
		owner domain.ExtensionID,
		key string,
		ifRevision *uint64,
	) error
}
