package intake

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

type Committing interface {
	Commit(
		ctx context.Context,
		chatID string,
		runnerID string,
		ev canonical.Event,
		src ingest.Source,
		refs ingest.Refs,
		asked answer.Prompt,
	) (
		fx ingest.Effects,
		held answer.Waiter,
		err error,
	)
	ArmManualCompaction(
		chatID string,
	)
	ForgetChat(
		chatID string,
	)
}
