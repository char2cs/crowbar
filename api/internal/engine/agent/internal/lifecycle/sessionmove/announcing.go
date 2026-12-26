package sessionmove

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type announcing struct {
	store  ledgerport.Ledger
	owners ledgerport.Owners
	claim  Claim
}

func NewAnnounce(
	store ledgerport.Ledger,
	owners ledgerport.Owners,
	claim Claim,
) Announce {
	return &announcing{store: store, owners: owners, claim: claim}
}

func (a *announcing) Announce(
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
		return runner.Announce(st, providerID, sessionID, "", relayID, nil)
	})
}

func (a *announcing) AnnounceCleared(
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
		return runner.AnnounceCleared(st, providerID, sessionID)
	})
}

func (a *announcing) announce(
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
