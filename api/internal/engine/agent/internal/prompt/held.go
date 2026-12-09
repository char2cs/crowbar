package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Held struct {
	Hold *thread.LiveHold
	Park context.Context
}

func (h Held) Outside(
	wait func() error,
) error {
	return h.Hold.Outside(h.Park, wait)
}
