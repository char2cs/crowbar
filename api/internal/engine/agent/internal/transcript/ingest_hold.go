package transcript

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/admission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/holdback"
	deadletterport "github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
)

const reasonUnclaimedScope = "unclaimed_scope"

func (r *ingester) placeScope(
	ctx context.Context,
	chatID string,
	st ledger.State,
	frame holdback.Frame,
	src *ingest.Source,
) (
	held bool,
	err error,
) {
	switch {
	case admission.HandsBackUnbound(st, frame.Ev):
		r.holdFrame(ctx, chatID, frame)
		return true, nil
	case !admission.NamesAnotherConversation(src.SessionID, frame.Ev, frame.Channel):
		return false, nil
	case st.ScopeOpen(frame.Ev.SessionID):
		src.Scope = frame.Ev.SessionID
		return false, nil
	case admission.AwaitsBind(st, frame.Ev):
		r.holdFrame(ctx, chatID, frame)
		return true, nil
	}
	return false, fmt.Errorf("transcript: hook: session %s: %w", frame.Ev.SessionID, deadletter.ErrForeignConversation)
}

func (r *ingester) holdFrame(
	ctx context.Context,
	chatID string,
	frame holdback.Frame,
) {
	if evicted, full := r.holding.Hold(chatID, frame); full {
		r.unclaimed(ctx, chatID, []holdback.Frame{evicted})
	}
}

func (r *ingester) drain(
	ctx context.Context,
	chatID string,
	scope string,
) {
	for _, frame := range r.holding.Claim(chatID, scope) {
		_, _, err := r.Dispatch(ctx, frame.Runner, frame.Agent, frame.Ev, frame.Raw, frame.Channel)
		if err != nil {
			slog.WarnContext(ctx, "transcript: a held frame of a bound subagent",
				"chat_id", chatID, "scope", scope, "event", frame.Ev.Kind, "err", err)
			r.deadLetterFrame(ctx, chatID, frame, drainReason(err))
		}
	}
}

func (r *ingester) unclaimed(
	ctx context.Context,
	chatID string,
	frames []holdback.Frame,
) {
	for _, frame := range frames {
		r.deadLetterFrame(ctx, chatID, frame, reasonUnclaimedScope)
	}
}

func (r *ingester) settleUnclaimed(
	ctx context.Context,
	chatID string,
	frames []holdback.Frame,
) {
	var rest []holdback.Frame
	for _, frame := range frames {
		if frame.Ev.Kind != canonical.HookSubagentResult {
			rest = append(rest, frame)
			continue
		}
		r.dispatchHandBack(ctx, chatID, frame)
	}
	r.unclaimed(ctx, chatID, rest)
}

func (r *ingester) dispatchHandBack(
	ctx context.Context,
	chatID string,
	frame holdback.Frame,
) {
	_, _, err := r.Dispatch(ctx, frame.Runner, frame.Agent, frame.Ev, frame.Raw, frame.Channel)
	if err == nil {
		return
	}
	slog.WarnContext(ctx, "transcript: a held hand-back nothing bound",
		"chat_id", chatID, "scope", holdback.Scope(frame.Ev), "err", err)
	r.deadLetterFrame(ctx, chatID, frame, drainReason(err))
}

func (r *ingester) deadLetterFrame(
	ctx context.Context,
	chatID string,
	frame holdback.Frame,
	reason string,
) {
	err := r.deps.DeadLetters.DeadLetter(context.WithoutCancel(ctx), deadletterport.Letter{
		ChatID: chatID, RunnerID: frame.Runner.ID, Provider: frame.Runner.ProviderID, Event: frame.Ev.Kind,
		Reason: reason, Payload: frame.Raw,
	})
	if err != nil {
		slog.ErrorContext(ctx, "transcript: dead-letter a held frame", "chat_id", chatID, "err", err)
	}
}

func drainReason(
	err error,
) string {
	switch {
	case errors.Is(err, deadletter.ErrForeignConversation):
		return deadletter.ReasonForeign
	case errors.Is(err, hook.ErrNotRecorded):
		return deadletter.ReasonNotRecorded
	}
	return deadletter.ReasonWriteFailed
}
