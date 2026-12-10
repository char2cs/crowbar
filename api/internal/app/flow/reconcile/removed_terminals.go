package reconcile

import "context"

type RemovedTerminals interface {
	ListSessionsForThread(
		threadID string,
	) []string
	KillForThread(
		ctx context.Context,
		threadID string,
	)
}
