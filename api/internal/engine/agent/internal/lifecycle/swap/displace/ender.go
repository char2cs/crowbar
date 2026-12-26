package displace

import (
	"context"
)

type Ender interface {
	MarkOutgoingEnding(
		threadID string,
	)
	QuitOutgoingCLI(
		ctx context.Context,
		threadID string,
	) error
}
