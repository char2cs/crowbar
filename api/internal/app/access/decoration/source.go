package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type Source interface {
	Decorations(ctx context.Context, spaceID string) (shape.DecorationSnapshot, error)
}
