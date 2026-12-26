package runner

import (
	"context"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
)

type turnRetirer struct {
	ingest intake.Exiting
}

func NewTurnRetirer(
	ingest intake.Exiting,
) runnerdep.TurnRetirer {
	return turnRetirer{ingest: ingest}
}

func (t turnRetirer) Retire(
	threadID string,
	runnerID string,
) {
	t.ingest.Retire(context.Background(), threadID, runnerID)
}

func (t turnRetirer) ForgetTelemetry(
	ctx context.Context,
	threadID string,
) {
	t.ingest.ForgetTelemetry(ctx, threadID)
}

func (t turnRetirer) ExitRows(
	st ledger.State,
	threadID string,
	runnerID string,
) (
	[]ledger.Row,
	error,
) {
	return t.ingest.ExitRows(st, threadID, runnerID)
}
