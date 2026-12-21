package invoke

import (
	"context"
)

type ShellText interface {
	Of(
		ctx context.Context,
		threadID string,
		shellID string,
	) (
		text string,
		err error,
	)
}
