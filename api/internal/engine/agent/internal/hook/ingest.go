package hook

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
)

type Ingest interface {
	Hook(
		ctx context.Context,
		runnerID string,
		provider string,
		event string,
		raw []byte,
		channel model.Channel,
	) (
		deadletter.IngestReply,
		error,
	)
}
