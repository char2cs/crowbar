package transcript

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const reasonUnclaimedScope = "unclaimed_scope"

func (r *Ingest) placeScope(
	ctx context.Context,
	chatID string,
	st ledger.State,
	frame heldFrame,
	src *RowSource,
) (
	held bool,
	err error,
) {
	switch {
	case handsBackUnbound(st, frame.ev):
		r.holdFrame(ctx, chatID, frame)
		return true, nil
	case !namesAnotherConversation(src.SessionID, frame.ev, frame.channel):
		return false, nil
	case st.ScopeOpen(frame.ev.SessionID):
		src.Scope = frame.ev.SessionID
		return false, nil
	case awaitsBind(st, frame.ev):
		r.holdFrame(ctx, chatID, frame)
		return true, nil
	}
	return false, fmt.Errorf("transcript: hook: session %s: %w", frame.ev.SessionID, ErrForeignConversation)
}

func (r *Ingest) holdFrame(
	ctx context.Context,
	chatID string,
	frame heldFrame,
) {
	if evicted, full := r.unbound.hold(chatID, frame); full {
		r.unclaimed(ctx, chatID, []heldFrame{evicted})
	}
}

func (r *Ingest) drain(
	ctx context.Context,
	chatID string,
	scope string,
) {
	for _, frame := range r.unbound.claim(chatID, scope) {
		_, _, err := r.Dispatch(ctx, frame.runner, frame.agent, frame.ev, frame.raw, frame.channel)
		if err != nil {
			slog.WarnContext(ctx, "transcript: a held frame of a bound subagent",
				"chat_id", chatID, "scope", scope, "event", frame.ev.Kind, "err", err)
			r.deadLetterFrame(ctx, chatID, frame, drainReason(err))
		}
	}
}

func (r *Ingest) unclaimed(
	ctx context.Context,
	chatID string,
	frames []heldFrame,
) {
	for _, frame := range frames {
		r.deadLetterFrame(ctx, chatID, frame, reasonUnclaimedScope)
	}
}

func (r *Ingest) settleUnclaimed(
	ctx context.Context,
	chatID string,
	frames []heldFrame,
) {
	var rest []heldFrame
	for _, frame := range frames {
		if frame.ev.Kind != hook.SubagentResult {
			rest = append(rest, frame)
			continue
		}
		r.dispatchHandBack(ctx, chatID, frame)
	}
	r.unclaimed(ctx, chatID, rest)
}

func (r *Ingest) dispatchHandBack(
	ctx context.Context,
	chatID string,
	frame heldFrame,
) {
	_, _, err := r.Dispatch(ctx, frame.runner, frame.agent, frame.ev, frame.raw, frame.channel)
	if err == nil {
		return
	}
	slog.WarnContext(ctx, "transcript: a held hand-back nothing bound",
		"chat_id", chatID, "scope", heldScope(frame.ev), "err", err)
	r.deadLetterFrame(ctx, chatID, frame, drainReason(err))
}

func heldScope(
	ev canonical.Event,
) string {
	if ev.Kind == hook.SubagentResult && ev.Subagent != nil {
		return ev.Subagent.ID
	}
	return ev.SessionID
}

func (r *Ingest) deadLetterFrame(
	ctx context.Context,
	chatID string,
	frame heldFrame,
	reason string,
) {
	err := r.deps.DeadLetters.DeadLetter(context.WithoutCancel(ctx), port.DeadLetter{
		ChatID: chatID, RunnerID: frame.runner.ID, Provider: frame.runner.ProviderID, Event: frame.ev.Kind,
		Reason: reason, Payload: frame.raw,
	})
	if err != nil {
		slog.ErrorContext(ctx, "transcript: dead-letter a held frame", "chat_id", chatID, "err", err)
	}
}

func drainReason(
	err error,
) string {
	switch {
	case errors.Is(err, ErrForeignConversation):
		return reasonForeign
	case errors.Is(err, port.ErrHookNotRecorded):
		return reasonNotRecorded
	}
	return reasonWriteFailed
}
