package extensionlife

import "context"

type QueueChanges interface {
	Changes(
		ctx context.Context,
	) <-chan struct{}
}
