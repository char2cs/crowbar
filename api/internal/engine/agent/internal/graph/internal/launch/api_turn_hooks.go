package launch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

type apiTurnHooks struct {
	hook deadletter.IngestHook
}

func (a apiTurnHooks) Hook(
	ctx context.Context,
	runnerID string,
	providerID string,
	event string,
	raw []byte,
) (
	reply []byte,
	held answer.Waiter,
	err error,
) {
	ingested, err := a.hook.Hook(ctx, runnerID, providerID, event, raw, model.ChannelAPI)
	return ingested.Body, ingested.Held, err
}
