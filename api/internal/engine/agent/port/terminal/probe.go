package terminal

import "context"

type Probe interface {
	SessionLive(
		ctx context.Context,
		sessionID string,
	) bool
}
