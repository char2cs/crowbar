package interrupt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type KillThread struct {
	end *halt.StopEnd
}

func NewKillThread(
	end *halt.StopEnd,
) *KillThread {
	return &KillThread{end: end}
}

func (k *KillThread) Kill(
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
