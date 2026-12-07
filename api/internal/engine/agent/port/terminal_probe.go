package port

import "context"

type TerminalProbe interface {
	SessionLive(
		ctx context.Context,
		sessionID string,
	) bool
}
