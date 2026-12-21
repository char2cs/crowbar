package interrupt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Interrupt interface {
	For(
		ctx context.Context,
		runner model.Runner,
	) func(context.Context)
}
