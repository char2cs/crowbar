package timer

import (
	"context"
	"errors"
	"time"
)

type joined []Expirer

func Joined(
	expirers ...Expirer,
) Expirer {
	return joined(expirers)
}

func (j joined) Expire(
	ctx context.Context,
	now time.Time,
) error {
	failures := make([]error, 0, len(j))
	for _, expirer := range j {
		failures = append(failures, expirer.Expire(ctx, now))
	}
	return errors.Join(failures...)
}
