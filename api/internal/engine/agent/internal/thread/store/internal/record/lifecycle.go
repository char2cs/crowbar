package record

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Lifecycle interface {
	Subscribe(observer func(context.Context, modelrecord.Change))
	Shutdown(
		ctx context.Context,
	) error
}
