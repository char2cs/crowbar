package invoke

import (
	"context"
)

type ShellStopper interface {
	Stop(
		ctx context.Context,
		threadID string,
		shellID string,
	) error
}
