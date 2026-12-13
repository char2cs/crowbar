package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type DropSource interface {
	Operations(ctx context.Context, h home.Home) ([]legacyOperation, error)
}
