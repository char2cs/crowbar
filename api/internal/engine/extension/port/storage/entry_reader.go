package storage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type EntryReader interface {
	Get(
		ctx context.Context,
		owner domain.ExtensionID,
		key string,
	) (
		entry model.Entry,
		found bool,
		err error,
	)

	List(
		ctx context.Context,
		owner domain.ExtensionID,
		prefix string,
	) (
		[]string,
		error,
	)
}
