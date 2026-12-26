package sessionmove

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Claim interface {
	Claim(
		ctx context.Context,
		threadID string,
		providerID string,
		sessionID string,
		relayID string,
	) (
		[]ledger.Row,
		error,
	)
}
