package interrupt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
)

type KillThread interface {
	Kill(
		ctx context.Context,
		threadID string,
	) error
}

type killThread struct {
	end halt.StopEnd
}

func NewKillThread(
	end halt.StopEnd,
) KillThread {
	return &killThread{end: end}
}

func (k *killThread) Kill(
	ctx context.Context,
	threadID string,
) error {
	return k.end.End(context.WithoutCancel(ctx), threadID, StopInterruptFunc(killsOutright))
}

func killsOutright(
	_ context.Context,
	_ model.Runner,
) func(context.Context) {
	return nil
}
