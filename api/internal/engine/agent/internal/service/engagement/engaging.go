package engagement

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type engaging struct {
	records Records
	turns   Turns
	ledger  Ledger
}

func New(
	records Records,
	turns Turns,
	ledger Ledger,
) Engagement {
	return engaging{records: records, turns: turns, ledger: ledger}
}

func (e engaging) Working(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	state, err := e.records.State(ctx, id)
	if gone(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("agent: engagement: state of %s: %w", id, err)
	}
	if state == record.StatePending || state == record.StateRunning {
		return true, nil
	}
	held, err := e.ledger.State(ctx, id)
	if err != nil {
		return false, fmt.Errorf("agent: engagement: ledger of %s: %w", id, err)
	}
	return !unviewed.AtRest(held) || len(held.PendingAsks()) > 0, nil
}

func (e engaging) PersonWrote(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	_, err := e.records.State(ctx, id)
	if gone(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("agent: engagement: state of %s: %w", id, err)
	}
	held, err := e.ledger.State(ctx, id)
	if err != nil {
		return false, fmt.Errorf("agent: engagement: ledger of %s: %w", id, err)
	}
	if held.PromptedBy(background.AuthorPerson) {
		return true, nil
	}
	turns, err := e.turns.Turns(ctx, id)
	if err != nil {
		return false, fmt.Errorf("agent: engagement: turns of %s: %w", id, err)
	}
	return slices.ContainsFunc(turns, saidByPerson), nil
}

func gone(
	err error,
) bool {
	return err != nil && problem.CodeOf(err) == problem.NotFound
}

func saidByPerson(
	said chat.LedgerTurn,
) bool {
	return said.Role == chat.TurnRoleUser && said.Author == background.AuthorPerson
}
