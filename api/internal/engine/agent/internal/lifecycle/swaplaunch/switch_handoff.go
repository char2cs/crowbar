package swaplaunch

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swapdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type SwitchHandoff interface {
	Of(
		ctx context.Context,
		threadID string,
		providerID string,
		sessionID string,
	) (
		handover swapdep.SwitchHandover,
		err error,
	)
}

type switchHandoff struct {
	conversations swapdep.SwitchConversations
}

func NewSwitchHandoff(
	conversations swapdep.SwitchConversations,
) SwitchHandoff {
	return &switchHandoff{conversations: conversations}
}

func (h *switchHandoff) Of(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
) (
	handover swapdep.SwitchHandover,
	err error,
) {
	if sessionID == "" {
		return h.whole(ctx, threadID)
	}
	turns, err := h.conversations.Turns(ctx, threadID)
	if err != nil {
		return swapdep.SwitchHandover{}, fmt.Errorf("lifecycle: switch provider: last turn on the session: %w", err)
	}
	leftAt := lastTurnOn(turns, providerID, sessionID)
	conversation, err := h.conversations.Since(ctx, threadID, leftAt)
	if err != nil {
		return swapdep.SwitchHandover{}, fmt.Errorf("lifecycle: switch provider: assemble handoff: %w", err)
	}
	return swapdep.SwitchHandover{Conversation: conversation, GapTurns: countAfter(turns, leftAt), Resuming: true}, nil
}

func (h *switchHandoff) whole(
	ctx context.Context,
	threadID string,
) (
	handover swapdep.SwitchHandover,
	err error,
) {
	conversation, err := h.conversations.Whole(ctx, threadID)
	if err != nil {
		return swapdep.SwitchHandover{}, fmt.Errorf("lifecycle: switch provider: assemble handoff: %w", err)
	}
	return swapdep.SwitchHandover{Conversation: conversation}, nil
}

func lastTurnOn(
	turns []model.LedgerTurn,
	providerID string,
	sessionID string,
) (
	at time.Time,
) {
	for _, turn := range turns {
		onSession := turn.Provider == providerID && turn.SessionID == sessionID
		if onSession && turn.At.After(at) {
			at = turn.At
		}
	}
	return at
}

func countAfter(
	turns []model.LedgerTurn,
	cut time.Time,
) (
	count int,
) {
	for _, turn := range turns {
		if turn.At.After(cut) {
			count++
		}
	}
	return count
}
