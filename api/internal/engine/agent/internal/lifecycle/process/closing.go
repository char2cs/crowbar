package process

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Closing interface {
	EndProcesses(
		ctx context.Context,
		runner model.Runner,
	) (
		ptyExits bool,
		err error,
	)
	Quit(
		ctx context.Context,
		runner model.Runner,
		cause string,
	) error
	ClaimEnd(
		runnerID string,
	) (
		claim thread.LiveClaim[live.RunnerExit],
		ok bool,
	)
}
