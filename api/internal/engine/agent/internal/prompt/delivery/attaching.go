package delivery

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type attaching struct {
	ledger   ledgerport.Ledger
	handoffs Handoffs
}

func NewHandoff(
	ledger ledgerport.Ledger,
	handoffs Handoffs,
) Handoff {
	return &attaching{ledger: ledger, handoffs: handoffs}
}

func (h *attaching) Attach(
	ctx context.Context,
	threadID string,
	planned modeldelivery.Plan[*mapping.AliasDescriptor],
) (
	modeldelivery.Plan[*mapping.AliasDescriptor],
	error,
) {
	leftAt, err := h.leftAt(ctx, threadID, planned.Provider, planned.Launch.ResumeID)
	if err != nil {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, err
	}
	turned, err := h.turnedSinceOutgoing(ctx, threadID, planned.Provider, planned.Outgoing)
	if err != nil {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, err
	}
	if turned {
		return planned, nil
	}
	conversation, err := h.assemble(ctx, threadID, planned, leftAt)
	if err != nil {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, fmt.Errorf("prompt: send: assemble handoff: %w", err)
	}
	planned.Conversation = conversation
	return planned, nil
}

func (h *attaching) assemble(
	ctx context.Context,
	threadID string,
	planned modeldelivery.Plan[*mapping.AliasDescriptor],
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

func (h *attaching) leftAt(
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

func (h *attaching) turnedSinceOutgoing(
	ctx context.Context,
	threadID string,
	providerID string,
	outgoing model.Runner,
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
