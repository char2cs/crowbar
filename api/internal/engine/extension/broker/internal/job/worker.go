package job

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

type Worker interface {
	Run(ctx context.Context, order work.Order, started func()) (result work.Result)
}
