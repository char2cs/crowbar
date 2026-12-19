package control

import "context"

type Displacer interface {
	MarkDisplaced(
		threadID string,
	)
	QuitOutgoing(
		ctx context.Context,
		threadID string,
	) error
}
