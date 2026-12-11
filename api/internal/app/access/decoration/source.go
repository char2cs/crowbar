package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type Source interface {
	Decorations(ctx context.Context, spaceID string) (extension.DecorationSnapshot, error)
}
