package terminal

import (
	"context"
)

type Launcher interface {
	CreateForThread(
		ctx context.Context,
		threadID string,
		profileID string,
	) (
		sessionID string,
		err error,
	)
	CreateForSpace(
		ctx context.Context,
		spaceID string,
		profileID string,
	) (
		sessionID string,
		err error,
	)
}
