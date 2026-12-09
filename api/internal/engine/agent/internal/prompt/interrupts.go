package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Interrupts interface {
	Interrupt(
		ctx context.Context,
		runner model.Runner,
	) bool
}
