package lease

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/timer"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
)

func Start(
	ctx context.Context,
	rows store.Operations,
	ticker timer.Ticker,
	report timer.Reporter,
) (
	stop func(),
	err error,
) {
	expiry := timer.New(New(rows, ticker), ticker, report)
	if err := expiry.Start(ctx); err != nil {
		return nil, fmt.Errorf("repository/operation: expiry: %w", err)
	}
	return expiry.Stop, nil
}
