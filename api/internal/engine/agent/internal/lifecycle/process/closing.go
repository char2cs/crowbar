package process

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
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
		claim table.Claim[runlive.RunnerExit],
		ok bool,
	)
}
