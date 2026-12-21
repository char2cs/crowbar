package runstate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Phases interface {
	Of(
		threadID string,
	) model.Phase
}
