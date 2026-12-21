package wire

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
)

func Handoff(
	stores Stores,
	owner extension.ID,
) interface {
	Put(
		ctx context.Context,
		key string,
		value []byte,
	) error
} {
	return migration.NewHandoff(stores.Migration, owner)
}
