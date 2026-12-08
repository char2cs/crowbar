package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type DropSource interface {
	Operations(ctx context.Context, h home.Home) ([]domain.Operation, error)
}
