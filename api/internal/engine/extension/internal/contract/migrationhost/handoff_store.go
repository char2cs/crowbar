package migrationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type HandoffStore interface {
	Put(
		ctx context.Context,
		owner extension.ID,
		key string,
		value []byte,
	) error

	Read(
		ctx context.Context,
		owner extension.ID,
	) (
		kept map[string][]byte,
		err error,
	)

	Discard(
		ctx context.Context,
		owner extension.ID,
	) error
}
