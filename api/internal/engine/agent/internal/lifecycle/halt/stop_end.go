package halt

import (
	"context"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
)

type StopEnd interface {
	End(
		ctx context.Context,
		threadID string,
		interrupts runnerdep.StopInterrupts,
	) error
}
