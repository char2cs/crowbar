package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type StopInterrupts interface {
	For(
		ctx context.Context,
		runner model.Runner,
	) func(context.Context)
}
