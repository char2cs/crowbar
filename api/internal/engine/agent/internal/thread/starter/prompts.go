package starter

import "context"

type Prompts interface {
	Deliver(
		ctx context.Context,
		threadID string,
		prompt string,
	) error
}
