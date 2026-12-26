package reaper

import "context"

type SessionKiller interface {
	Kill(
		ctx context.Context,
		sessionID string,
	) error
}
