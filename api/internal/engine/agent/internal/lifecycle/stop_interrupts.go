package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type StopInterrupts interface {
	For(
		ctx context.Context,
		runner session.Runner,
	) func(context.Context)
}
