package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/ingestrole"
)

type turnRetirer struct {
	ingest ingestrole.Exiting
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
