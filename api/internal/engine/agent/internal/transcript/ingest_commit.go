package transcript

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func (r *Ingest) commit(
	ctx context.Context,
	chatID string,
	runnerID string,
	ev canonical.Event,
	src RowSource,
	refs PayloadRefs,
) (
	RowEffects,
	error,
) {
	var done ingestCommitted
	err := r.attempt(runnerID, ev, src, func(with RowSource) (err error) {
		done, err = r.write(ctx, chatID, ev, with, refs)
		return err
	})
	if err != nil {
		return RowEffects{}, err
	}
	r.settle(ctx, chatID, runnerID, ev, done)
	return done.fx, nil
}

func (r *Ingest) write(
	ctx context.Context,
	chatID string,
	ev canonical.Event,
	src RowSource,
	refs PayloadRefs,
) (
	done ingestCommitted,
	err error,
) {
	done.rows, done.after, err = r.deps.Ledger.Do(ctx, chatID, func(
		st ledger.State,
	) (
		rows []ledger.Row,
		err error,
	) {
		rows, done.fx, err = Map(st, ev, src, refs)
		done.fx.Bound = boundScope(rows)
		return rows, err
	})
	return done, err
}

func (r *Ingest) attempt(
	runnerID string,
	ev canonical.Event,
	src RowSource,
	write func(RowSource) error,
) error {
	if !src.OpensTurn && !endsOwnTurn(ev.Kind) {
		return write(src)
	}
	opened, err := r.deps.Turns.TurnRunner(runnerID, func(session.Runner) error {
		held := src
		held.Held = true
		return write(held)
	})
	if opened {
		return err
	}
	src.Held = false
	return write(src)
}

func endsOwnTurn(
	kind string,
) bool {
	return kind == hook.UserPrompt || kind == hook.TurnStop || kind == hook.SubagentResult
}

func (r *Ingest) settle(
	ctx context.Context,
	chatID string,
	runnerID string,
	ev canonical.Event,
	done ingestCommitted,
) {
	fx := done.fx
	if fx.Live != nil {
		r.publishLive(chatID, runnerID, *fx.Live)
	}
	if len(done.rows) > 0 {
		r.drafts.DropRecorded(chatID, runnerID, done.after)
	}
	if fx.Title != "" {
		r.rename(ctx, chatID, fx.Title)
	}
	if fx.Ended != "" {
		r.drafts.Forget(chatID, runnerID, fx.Ended)
	}
	if fx.Bound != "" {
		r.drain(ctx, chatID, fx.Bound)
	}
	if !startingSubagent(done.after) {
		r.settleUnclaimed(ctx, chatID, r.unbound.release(chatID))
	}
	if fx.Unbound != "" {
		slog.WarnContext(ctx, "transcript: ingest hook: an ask's input names none of its tool's open calls",
			"chat_id", chatID, "tool_name", ev.Choice.ToolName, "ask_id", fx.Unbound)
	}
}

func (r *Ingest) rename(
	ctx context.Context,
	chatID string,
	prompt string,
) {
	err := r.deps.Titles.RenameThread(ctx, chatID, deriveTitle(prompt), "derived")
	if err != nil {
		slog.WarnContext(ctx, "transcript: ingest hook: derived title", "err", err, "chat_id", chatID)
	}
}
