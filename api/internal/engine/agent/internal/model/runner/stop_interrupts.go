package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type StopInterrupts func(
	ctx context.Context,
	runner model.Runner,
) func(context.Context)
