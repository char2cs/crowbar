package displace

import (
	"context"
)

type SwitchEnder interface {
	MarkOutgoingEnding(
		threadID string,
	)
	QuitOutgoingCLI(
		ctx context.Context,
		threadID string,
	) error
}
