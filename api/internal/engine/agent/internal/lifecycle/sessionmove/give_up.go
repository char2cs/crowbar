package sessionmove

import (
	"context"
)

type GiveUp interface {
	GiveUp(
		ctx context.Context,
		owner string,
		toThread string,
		providerID string,
		sessionID string,
	) error
}
