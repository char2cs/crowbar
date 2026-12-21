package interrupt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Interrupter interface {
	For(
		ctx context.Context,
		runner model.Runner,
	) func(context.Context)
}
