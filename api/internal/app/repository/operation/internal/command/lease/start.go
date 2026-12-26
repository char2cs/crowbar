package lease

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/timer"
)

func Start(
	ctx context.Context,
	expirer timer.Expirer,
	ticker timer.Ticker,
	report timer.Reporter,
) (
	stop func(),
	err error,
) {
	expiry := timer.New(expirer, ticker, report)
	if err := expiry.Start(ctx); err != nil {
		return nil, fmt.Errorf("repository/operation: expiry: %w", err)
	}
	return expiry.Stop, nil
}
