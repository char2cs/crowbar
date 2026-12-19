package delivery

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Handoff struct {
	ledger   port.Ledger
	handoffs store.Handoffs
}

func NewHandoff(
	ledger port.Ledger,
	handoffs store.Handoffs,
) *Handoff {
	return &Handoff{ledger: ledger, handoffs: handoffs}
}

func (h *Handoff) Attach(
	ctx context.Context,
	threadID string,
	planned Plan,
) (
	Plan,
	error,
) {
	leftAt, err := h.leftAt(ctx, threadID, planned.Provider, planned.Launch.ResumeID)
	if err != nil {
		return Plan{}, err
	}
	turned, err := h.turnedSinceOutgoing(ctx, threadID, planned.Provider, planned.Outgoing)
	if err != nil {
		return Plan{}, err
	}
	if turned {
		return planned, nil
	}
	conversation, err := h.assemble(ctx, threadID, planned, leftAt)
	if err != nil {
		return Plan{}, fmt.Errorf("prompt: send: assemble handoff: %w", err)
	}
	planned.Conversation = conversation
	return planned, nil
}

func (h *Handoff) assemble(
	ctx context.Context,
	threadID string,
	planned Plan,
	leftAt time.Time,
) (
	string,
	error,
) {
	if planned.Resuming {
		return h.handoffs.AssembleResumed(ctx, threadID, leftAt)
	}
	return h.handoffs.AssembleFresh(ctx, threadID)
}

func (h *Handoff) leftAt(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
) (
	at time.Time,
	err error,
) {
	if sessionID == "" {
		return time.Time{}, nil
	}
	turns, err := h.handoffs.Turns(ctx, threadID)
	if err != nil {
		return time.Time{}, fmt.Errorf("prompt: last turn on the session: %w", err)
	}
	for _, turn := range turns {
		onSession := turn.Provider == providerID && turn.SessionID == sessionID
		if onSession && turn.At.After(at) {
			at = turn.At
		}
	}
	return at, nil
}

func (h *Handoff) turnedSinceOutgoing(
	ctx context.Context,
	threadID string,
	providerID string,
	outgoing session.Runner,
) (
	bool,
	error,
) {
	if outgoing.ID == "" || outgoing.ProviderID != providerID {
		return false, nil
	}
	st, err := h.ledger.State(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("prompt: send: check live runner history: %w", err)
	}
	_, turned := st.RunnerTurn(outgoing.ID)
	return turned, nil
}
