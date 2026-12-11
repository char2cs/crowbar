package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Feeds interface {
	Subscribe(
		ctx context.Context,
		id string,
		since int64,
		windowBytes int64,
	) (
		frames <-chan agent.Frame,
		err error,
	)
	Rows(
		ctx context.Context,
		id string,
		before int64,
		bytes int64,
	) (
		page agent.RowsPage,
		err error,
	)
	Row(
		ctx context.Context,
		id string,
		seq int64,
	) (
		row ledger.Row,
		err error,
	)
}
