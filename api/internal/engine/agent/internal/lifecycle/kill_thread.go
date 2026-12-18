package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type KillThread struct {
	end *StopEnd
}

func NewKillThread(
	end *StopEnd,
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
	_ session.Runner,
) func(context.Context) {
	return nil
}
