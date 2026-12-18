package ingestrole

import (
	"context"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Watching interface {
	Snapshot(
		chatID string,
		st ledger.State,
	) []ledger.FeedDelta
	LiveDiff(
		chatID string,
		runnerID string,
	) string
	FailTurnOnNotice(
		ctx context.Context,
		runner model.Runner,
		notice model.TerminalNotice,
	)
}
