package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type ResumeSessionAnnouncer interface {
	Announce(
		ctx context.Context,
		threadID string,
		providerID string,
		sessionID string,
		relayID string,
	) (
		[]ledger.Row,
		error,
	)
	AnnounceCleared(
		ctx context.Context,
		threadID string,
		providerID string,
		sessionID string,
	) (
		[]ledger.Row,
		error,
	)
}
