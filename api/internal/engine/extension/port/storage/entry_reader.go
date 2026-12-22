package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
)

type EntryReader interface {
	Get(
		ctx context.Context,
		owner extension.ID,
		key string,
	) (
		entry storageop.Entry,
		found bool,
		err error,
	)

	List(
		ctx context.Context,
		owner extension.ID,
		prefix string,
	) (
		[]string,
		error,
	)
}
