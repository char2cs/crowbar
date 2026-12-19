package guard

import (
	"context"
	"fmt"

	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
)

func (g *Guard) Replay(
	ctx context.Context,
	threadID string,
	requestID string,
	text string,
) (
	submission modelsubmission.Submission,
	done bool,
	err error,
) {
	st, err := g.deps.Settler.Orphaned(ctx, threadID)
	if err != nil {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: %w", err)
	}
	prior, replay, err := entry.Prior(st, requestID, text)
	if err != nil {
		return modelsubmission.Submission{}, true, err
	}
	if !replay {
		return modelsubmission.Submission{}, false, nil
	}
	carrier, ok := g.deps.Runners.ByRunner(prior.RunnerID)
	if !ok {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: resend: carrier: %w", fault.ErrNoLiveRunner)
	}
	return modelsubmission.Submission{RunnerID: prior.RunnerID, TerminalSessionID: carrier.TerminalSession}, true, nil
}
