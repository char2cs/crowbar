package interrupt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
)

type killing struct {
	end func(ctx context.Context, threadID string, interrupts runnerdep.StopInterrupts) error
}

func NewKillThread(
	end func(ctx context.Context, threadID string, interrupts runnerdep.StopInterrupts) error,
) KillThread {
	return &killing{end: end}
}

func (k *killing) Kill(
	ctx context.Context,
	threadID string,
) error {
	return k.end(context.WithoutCancel(ctx), threadID, killsOutright)
}

func killsOutright(
	_ context.Context,
	_ model.Runner,
) func(context.Context) {
	return nil
}
