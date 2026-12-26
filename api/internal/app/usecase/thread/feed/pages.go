package feed

import (
	"context"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Pages interface {
	Subscribe(
		ctx context.Context,
		threadID string,
		since int64,
		windowBytes int64,
	) (
		<-chan agent.Frame,
		error,
	)
	Rows(
		ctx context.Context,
		threadID string,
		before int64,
		bytes int64,
	) (
		agent.RowsPage,
		error,
	)
	Row(
		ctx context.Context,
		threadID string,
		seq int64,
	) (
		ledgerrow.Row,
		error,
	)
}
