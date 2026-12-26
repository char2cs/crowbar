package progress

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Phases interface {
	Of(
		threadID string,
	) model.Phase
	Enter(
		ctx context.Context,
		threadID string,
		phase model.Phase,
	) (
		leave func(),
	)
}
