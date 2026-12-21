package shutdown

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
)

type StopRunner interface {
	Stop(
		ctx context.Context,
		threadID string,
		runner model.Runner,
		interrupts runnerdep.StopInterrupts,
	) (
		retiring bool,
		err error,
	)
}
