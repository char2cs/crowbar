package terminal

import "context"

type Reaper interface {
	Kill(
		ctx context.Context,
		sessionID string,
	) error
}
