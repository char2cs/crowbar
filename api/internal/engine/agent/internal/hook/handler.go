package hook

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
)

type Handler interface {
	Handle(
		ctx context.Context,
		segid string,
		provider string,
		event string,
		raw []byte,
		channel model.Channel,
	) (
		reply deadletter.IngestReply,
		err error,
	)
}
