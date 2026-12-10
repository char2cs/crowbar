package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type turnRetirer struct {
	ingest *transcript.Ingest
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
	st transcript.AliasLedgerState,
	threadID string,
	runnerID string,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	return t.ingest.ExitRows(st, threadID, runnerID)
}
