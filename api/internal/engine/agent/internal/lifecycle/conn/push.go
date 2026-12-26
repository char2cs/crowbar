package conn

import (
	"context"
)

type Push interface {
	Push(
		ctx context.Context,
		runnerID string,
		sessionID string,
		cwd string,
		text string,
	) (
		usedSessionID string,
		ok bool,
		err error,
	)
}
