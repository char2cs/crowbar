package shell

import (
	"context"
)

type Text interface {
	Of(
		ctx context.Context,
		threadID string,
		shellID string,
	) (
		text string,
		err error,
	)
}
