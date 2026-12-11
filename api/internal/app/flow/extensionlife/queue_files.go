package extensionlife

import "context"

type QueueFiles interface {
	Pending(
		ctx context.Context,
	) (
		[]QueueEntry,
		error,
	)
}
