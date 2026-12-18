package schedule

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

type Dispatcher interface {
	Dispatch(
		ctx context.Context,
		tick Tick,
	)
}

type Tick struct {
	Extension domain.ExtensionID
	Event     string
	SpaceID   string
}
