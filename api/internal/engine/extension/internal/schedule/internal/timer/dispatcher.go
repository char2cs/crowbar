package timer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule/internal/model"
)

type Dispatcher interface {
	Dispatch(
		ctx context.Context,
		tick model.Tick,
	)
}
