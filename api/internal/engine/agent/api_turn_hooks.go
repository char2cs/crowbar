package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type apiTurnHooks struct {
	hook *transcript.IngestHook
}

func (a apiTurnHooks) Hook(
	ctx context.Context,
	runnerID string,
	providerID string,
	event string,
	raw []byte,
) (
	reply []byte,
	ask string,
	err error,
) {
	ingested, err := a.hook.Hook(ctx, runnerID, providerID, event, raw, session.ChannelAPI)
	return ingested.Body, ingested.Ask, err
}
