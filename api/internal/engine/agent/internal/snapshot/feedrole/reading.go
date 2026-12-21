package feedrole

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
)

type Reading interface {
	Blob(
		ctx context.Context,
		threadID string,
		ref string,
	) (
		[]byte,
		error,
	)
	Rows(
		ctx context.Context,
		threadID string,
		before int64,
		bytes int64,
	) (
		page frame.RowsPage,
		err error,
	)
	Row(
		ctx context.Context,
		threadID string,
		seq int64,
	) (
		ledger.Row,
		error,
	)
}
