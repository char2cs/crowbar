package control

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type Interrupts interface {
	Interrupt(
		ctx context.Context,
		runner session.Runner,
	) bool
}
