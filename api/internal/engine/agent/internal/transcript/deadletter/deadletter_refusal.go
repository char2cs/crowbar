package deadletter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
)

func (i *hookIngester) Refusals(
	ctx context.Context,
) (
	int,
	error,
) {
	n, err := i.deps.DeadLetters.DeadLetterCount(ctx, refusalReasons()...)
	if err != nil {
		return 0, fmt.Errorf("transcript: refusals: %w", err)
	}
	return n, nil
}

func (i *hookIngester) deadLetter(
	ctx context.Context,
	call deadletterCall,
	chatID string,
	reason string,
) error {
	err := i.deps.DeadLetters.DeadLetter(context.WithoutCancel(ctx), deadletter.Letter{
		ChatID: chatID, RunnerID: call.runnerID, Provider: call.provider, Event: call.event,
		Reason: reason, Payload: call.Raw,
	})
	if err != nil {
		return fmt.Errorf("transcript: dead letter %s: %w", reason, err)
	}
	return nil
}

func (i *hookIngester) refuse(
	ctx context.Context,
	call deadletterCall,
	chatID string,
	reason string,
	refused error,
) error {
	if ctx.Err() != nil {
		reason = reasonSenderGone
	}
	if err := i.deadLetter(ctx, call, chatID, reason); err != nil {
		slog.ErrorContext(ctx, "transcript: refuse a hook", "runner_id", call.runnerID, "event", call.event, "err", err)
	}
	return refused
}

func (i *hookIngester) unmappable(
	ctx context.Context,
	call deadletterCall,
	runner model.Runner,
	cause error,
) error {
	chatID := runner.CurrentChatID
	refused := fmt.Errorf("%w: %s: %w", ErrUnmappable, call.event, cause)
	row, err := modelledger.NewRow(modelledger.KindMarker, "", "", session.Marker{
		Kind: ledgermarker.DeadLetter, Detail: call.event + ": " + cause.Error(),
	})
	if err != nil {
		return i.refuse(ctx, call, chatID, reasonUnmappable, refused)
	}
	err = i.record(ctx, call, runner, func() error {
		return i.mark(ctx, runner, call, row)
	})
	if err != nil {
		return err
	}
	return i.refuse(ctx, call, chatID, reasonUnmappable, refused)
}

func (i *hookIngester) mark(
	ctx context.Context,
	runner model.Runner,
	call deadletterCall,
	row modelledger.Row,
) error {
	err := i.deps.Turns.Mark(context.WithoutCancel(ctx), runner, row)
	if err != nil && !errors.Is(err, problem.ErrNotFound) {
		slog.ErrorContext(ctx, "transcript: mark an unmappable hook",
			"chat_id", runner.CurrentChatID, "event", call.event, "err", err)
		return nil
	}
	return err
}

const (
	reasonUnknownRunner = "unknown_runner"
	reasonUnknownChat   = "unknown_chat"
	ReasonForeign       = "foreign_conversation"
	ReasonNotRecorded   = "not_recorded"
	reasonUnmappable    = "unmappable"
	reasonNoDescriptor  = "no_descriptor"
	ReasonWriteFailed   = "write_failed"
	reasonSenderGone    = "sender_gone"
)

func refusalReasons() []string {
	return []string{reasonUnknownRunner, reasonUnknownChat, reasonUnmappable, reasonNoDescriptor, ReasonWriteFailed}
}
