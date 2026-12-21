package native

import (
	"context"
)

type View interface {
	Show(
		ctx context.Context,
		threadID string,
	) error

	Hide(
		ctx context.Context,
		threadID string,
	) error

	OnExit(
		threadID string,
		runnerID string,
	) (
		hook func(int, string),
	)
}
