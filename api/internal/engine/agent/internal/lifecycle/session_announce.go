package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SessionAnnounce struct {
	store  port.Ledger
	owners port.LedgerOwners
	claim  *SessionmoveClaim
}

func NewSessionAnnounce(
	store port.Ledger,
	owners port.LedgerOwners,
	claim *SessionmoveClaim,
) *SessionAnnounce {
	return &SessionAnnounce{store: store, owners: owners, claim: claim}
}

func (a *SessionAnnounce) Announce(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
	relayID string,
) (
	[]ledger.Row,
	error,
) {
	return a.announce(ctx, threadID, providerID, sessionID, relayID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return ledger.Announce(st, providerID, sessionID, "", relayID, nil)
	})
}

func (a *SessionAnnounce) AnnounceCleared(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
) (
	[]ledger.Row,
	error,
) {
	return a.announce(ctx, threadID, providerID, sessionID, "", func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return ledger.AnnounceCleared(st, providerID, sessionID)
	})
}

func (a *SessionAnnounce) announce(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
	relayID string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	error,
) {
	owner, owned, err := a.owners.SessionOwner(ctx, providerID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: announce session: owner: %w", err)
	}
	if owned && owner != threadID {
		return a.claim.Claim(ctx, threadID, providerID, sessionID, relayID)
	}
	rows, _, err := a.store.Do(ctx, threadID, decide)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: announce session: %w", err)
	}
	return rows, nil
}
