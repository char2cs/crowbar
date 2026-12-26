package guard

import (
	"context"
	"fmt"

	promptledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

func (g *guarding) Replay(
	ctx context.Context,
	threadID string,
	requestID string,
	text string,
) (
	submission modelsubmission.Submission,
	done bool,
	err error,
) {
	st, err := g.deps.Orphaned(ctx, threadID)
	if err != nil {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: %w", err)
	}
	prior, replay, err := g.deps.Prior(st, requestID, text)
	if err != nil {
		return modelsubmission.Submission{}, true, err
	}
	if !replay {
		return modelsubmission.Submission{}, false, nil
	}
	carrier, ok := g.deps.ByRunner(prior.RunnerID)
	if !ok && prior.Status == promptledger.StatusDelivered {
		return modelsubmission.Submission{RunnerID: prior.RunnerID}, true, nil
	}
	if !ok {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: resend: carrier: %w", record.ErrNoLiveRunner)
	}
	return modelsubmission.Submission{RunnerID: prior.RunnerID, TerminalSessionID: carrier.TerminalSession}, true, nil
}
