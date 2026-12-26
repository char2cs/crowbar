package process

import (
	"context"
)

type Displacing interface {
	MarkOutgoingEnding(
		threadID string,
	)
	QuitOutgoingCLI(
		ctx context.Context,
		threadID string,
	) error
}
