package entry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Recorder interface {
	Record(
		ctx context.Context,
		entry ledger.Entry,
	) (
		note string,
		err error,
	)
}
