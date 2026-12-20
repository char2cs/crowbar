package ingestrole

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
)

type Watching interface {
	Snapshot(
		chatID string,
		st ledger.State,
	) []session.FeedDelta
	LiveDiff(
		chatID string,
		runnerID string,
	) string
	FailTurnOnNotice(
		ctx context.Context,
		runner model.Runner,
		notice provider.TerminalNotice,
	)
}
