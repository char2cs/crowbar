package ledger

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Ledger interface {
	Do(
		ctx context.Context,
		chatID string,
		decide func(ledger.State) ([]ledger.Row, error),
	) (
		[]ledger.Row,
		ledger.State,
		error,
	)
	Append(
		ctx context.Context,
		chatID string,
		rows ...ledger.Row,
	) (
		[]ledger.Row,
		ledger.State,
		error,
	)
	State(
		ctx context.Context,
		chatID string,
	) (
		ledger.State,
		error,
	)
}
