package prompt

import (
	"context"

	threadphase "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type Phases interface {
	Enter(
		ctx context.Context,
		threadID string,
		phase threadphase.Phase,
	) (
		leave func(),
	)
}
