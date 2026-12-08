package thread

import "context"

type StartPrompts interface {
	Deliver(
		ctx context.Context,
		threadID string,
		prompt string,
	) error
}
