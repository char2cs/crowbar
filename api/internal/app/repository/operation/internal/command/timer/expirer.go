package timer

import (
	"context"
	"time"
)

type Expirer interface {
	Expire(
		ctx context.Context,
		now time.Time,
	) error
}
