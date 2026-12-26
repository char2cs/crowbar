package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
)

type Restorer interface {
	Restore(
		ctx context.Context,
		ent *entry.Entry,
	) (
		effects []func(),
		err error,
	)
}
