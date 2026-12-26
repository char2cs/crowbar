package usage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/model"
)

type Lifecycle interface {
	Close(ctx context.Context) (err error)
	Stats() (stats model.Stats)
}
