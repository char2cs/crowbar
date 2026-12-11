package port

import "context"

type LedgerWindow interface {
	Window(
		ctx context.Context,
		chatID string,
		spec WindowSpec,
		keep []string,
	) (
		after int64,
		err error,
	)
}
