package hook

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
)

type handling struct {
	ingest Ingest
}

func NewHandler(
	ingest Ingest,
) Handler {
	return &handling{ingest: ingest}
}

func (h *handling) Handle(
	ctx context.Context,
	segid string,
	provider string,
	event string,
	raw []byte,
	channel model.Channel,
) (
	reply deadletter.IngestReply,
	err error,
) {
	reply, err = h.ingest.Hook(ctx, segid, provider, event, raw, channel)
	if err != nil {
		return deadletter.IngestReply{}, fmt.Errorf("hook: handle %s: %w", event, err)
	}
	return reply, nil
}
