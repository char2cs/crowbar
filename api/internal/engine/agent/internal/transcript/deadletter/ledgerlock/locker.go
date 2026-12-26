package ledgerlock

import (
	"context"
)

type Locker interface {
	Lock(
		ctx context.Context,
		chatID string,
	) (
		unlock func(),
		err error,
	)
}
