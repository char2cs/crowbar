package runstate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Runners interface {
	ByThread(
		threadID string,
	) (
		model.Runner,
		bool,
	)
}
