package prompt

import (
	"context"

	modelprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"
)

func (p *Prompt) Retract(
	ctx context.Context,
	threadID string,
	requestID string,
	takeBack string,
) (
	retractor.Result,
	error,
) {
	defer p.flights.Enter(threadID, requestID)()
	return p.retractor.Retract(ctx, threadID, requestID, takeBack)
}

func (p *Prompt) Unqueue(
	ctx context.Context,
	threadID string,
	requestID string,
	takeBack string,
) (
	retractor.Result,
	error,
) {
	defer p.flights.Enter(threadID, requestID)()
	return p.retractor.Unqueue(ctx, threadID, requestID, takeBack)
}

func (p *Prompt) Outcomes(
	ctx context.Context,
	threadID string,
	requestIDs []string,
) (
	map[string]modelprompt.Outcome,
	error,
) {
	return p.inquirer.Outcomes(ctx, threadID, requestIDs)
}

func (p *Prompt) SettleOnBoot(
	ctx context.Context,
) error {
	return p.settler.OnBoot(ctx)
}
