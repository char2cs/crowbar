package lifecycle

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

var (
	ErrCompactionOffSurface = fmt.Errorf(
		"lifecycle: compaction is offered on Crowbar's own chat, not the provider's terminal: %w",
		model.ErrProblemUnprocessable,
	)
	ErrShellStopOffSurface = fmt.Errorf(
		"lifecycle: ending a shell is offered on Crowbar's own chat, not the provider's terminal: %w",
		model.ErrProblemUnprocessable,
	)
)
