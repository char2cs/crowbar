package intake

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Committing interface {
	Commit(
		ctx context.Context,
		chatID string,
		runnerID string,
		ev canonical.Event,
		src ingest.Source,
		refs ingest.Refs,
		asked port.AnswerPrompt,
	) (
		ingest.Effects,
		error,
	)
	ArmManualCompaction(
		chatID string,
	)
	ForgetChat(
		chatID string,
	)
}
