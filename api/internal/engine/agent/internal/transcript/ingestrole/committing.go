package ingestrole

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

type Committing interface {
	Commit(
		ctx context.Context,
		chatID string,
		runnerID string,
		ev canonical.Event,
		src row.Source,
		refs payload.Refs,
	) (
		row.Effects,
		error,
	)
	ArmManualCompaction(
		chatID string,
	)
	ForgetChat(
		chatID string,
	)
}
