package drop

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyoperation"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Source interface {
	Operations(ctx context.Context, h home.Home) ([]legacyoperation.Operation, error)
}
