package migrator

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Origins interface {
	Migrate(
		key domain.IdempotencyKey,
	) (
		built model.Context,
		err error,
	)
}
