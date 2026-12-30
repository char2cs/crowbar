package engagement

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/mover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/seal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type engaging struct {
	records     Records
	turns       chatlog.ReadTurns
	history     ledgerport.Ledger
	seals       seal.Book
	directories mover.Records
	judge       quiet.Judge
}

func New(
	records Records,
	turns chatlog.ReadTurns,
	history ledgerport.Ledger,
	seals seal.Book,
	directories mover.Records,
	judge quiet.Judge,
) Removal {
	return engaging{
		records: records, turns: turns, history: history, seals: seals, directories: directories, judge: judge,
	}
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
	verdict, err := e.judge.Of(ctx, id)
	if err != nil {
		return false, fmt.Errorf("agent: engagement: judge %s: %w", id, err)
	}
	return verdict.State != background.StateQuiet, nil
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
	held, err := e.history.State(ctx, id)
	if err != nil {
		return false, fmt.Errorf("agent: engagement: ledger of %s: %w", id, err)
	}
	if held.PromptedBy(background.AuthorPerson) {
		return true, nil
	}
	return e.saidByPersonIn(ctx, id)
}

func (e engaging) saidByPersonIn(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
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

func (e engaging) Seal(
	ctx context.Context,
	id string,
) (
	written bool,
	err error,
) {
	_, err = e.records.State(ctx, id)
	if gone(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("agent: engagement: state of %s: %w", id, err)
	}
	_, _, err = e.history.Do(ctx, id, func(held ledger.State) (
		[]ledgerrow.Row,
		error,
	) {
		e.seals.Seal(id)
		written = held.PromptedBy(background.AuthorPerson)
		return nil, nil
	})
	if err == nil && !written {
		written, err = e.saidByPersonIn(ctx, id)
	}
	if err != nil || written {
		e.seals.Unseal(id)
	}
	if err != nil {
		return false, fmt.Errorf("agent: engagement: seal %s: %w", id, err)
	}
	return written, nil
}

func (e engaging) Unseal(
	id string,
) {
	e.seals.Unseal(id)
}

func (e engaging) Keep(
	ctx context.Context,
	id string,
	dir string,
) error {
	held, err := e.directories.Get(ctx, id)
	if gone(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("agent: engagement: record of %s: %w", id, err)
	}
	if held.Cwd != "" {
		return nil
	}
	if _, err = e.directories.Apply(ctx, mover.Relocate{ThreadID: id, Cwd: dir}); err != nil {
		return fmt.Errorf("agent: engagement: keep the directory of %s: %w", id, err)
	}
	return nil
}

func saidByPerson(
	said chat.LedgerTurn,
) bool {
	return said.Role == chat.TurnRoleUser && said.Author == background.AuthorPerson
}
