package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SessionmoveClaim struct {
	store  port.Ledger
	owners port.LedgerOwners
	giveUp *SessionmoveGiveUp
}

func NewSessionmoveClaim(
	store port.Ledger,
	owners port.LedgerOwners,
	giveUp *SessionmoveGiveUp,
) *SessionmoveClaim {
	return &SessionmoveClaim{store: store, owners: owners, giveUp: giveUp}
}

func (m *SessionmoveClaim) Claim(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
	relayID string,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	owner, ok, err := m.owners.SessionOwner(ctx, providerID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: session owner: %w", err)
	}
	if !ok {
		return m.announce(ctx, threadID, providerID, sessionID, "", relayID)
	}
	st, err := m.store.State(ctx, threadID)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: claim session: %w", err)
	}
	held, err := m.heldRelayID(ctx, owner, providerID, sessionID)
	if err != nil {
		return nil, err
	}
	if conversation, holds := st.Conversation(providerID); !holds || !conversation.Resumable() {
		if err = m.giveUp.GiveUp(ctx, owner, threadID, providerID, sessionID); err != nil {
			return nil, err
		}
	}
	return m.announce(ctx, threadID, providerID, sessionID, owner, held)
}

func (m *SessionmoveClaim) announce(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
	owner string,
	relayID string,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	rows, _, err := m.store.Do(ctx, threadID, func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	) {
		return transcript.LedgerAnnounce(st, providerID, sessionID, owner, relayID, nil)
	})
	if err != nil {
		return nil, fmt.Errorf("lifecycle: announce session: %w", err)
	}
	return rows, nil
}

func (m *SessionmoveClaim) heldRelayID(
	ctx context.Context,
	owner string,
	providerID string,
	sessionID string,
) (
	string,
	error,
) {
	st, err := m.store.State(ctx, owner)
	if err != nil {
		return "", fmt.Errorf("lifecycle: held relay id: %w", err)
	}
	for _, conversation := range st.Conversations() {
		if conversation.Provider == providerID && conversation.SessionID == sessionID {
			return conversation.RelayID, nil
		}
	}
	return "", nil
}
