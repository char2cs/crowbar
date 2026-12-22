package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Source interface {
	Operations(ctx context.Context, h home.Home) ([]Operation, error)
}
