package lifecycle

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type SwitchHandoff struct {
	conversations SwitchConversations
}

func NewSwitchHandoff(
	conversations SwitchConversations,
) *SwitchHandoff {
	return &SwitchHandoff{conversations: conversations}
}

func (h *SwitchHandoff) Of(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
) (
	handover SwitchHandover,
	err error,
) {
	if sessionID == "" {
		return h.whole(ctx, threadID)
	}
	turns, err := h.conversations.Turns(ctx, threadID)
	if err != nil {
		return SwitchHandover{}, fmt.Errorf("lifecycle: switch provider: last turn on the session: %w", err)
	}
	leftAt := lastTurnOn(turns, providerID, sessionID)
	conversation, err := h.conversations.Since(ctx, threadID, leftAt)
	if err != nil {
		return SwitchHandover{}, fmt.Errorf("lifecycle: switch provider: assemble handoff: %w", err)
	}
	return SwitchHandover{Conversation: conversation, GapTurns: countAfter(turns, leftAt), Resuming: true}, nil
}

func (h *SwitchHandoff) whole(
	ctx context.Context,
	threadID string,
) (
	handover SwitchHandover,
	err error,
) {
	conversation, err := h.conversations.Whole(ctx, threadID)
	if err != nil {
		return SwitchHandover{}, fmt.Errorf("lifecycle: switch provider: assemble handoff: %w", err)
	}
	return SwitchHandover{Conversation: conversation}, nil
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
