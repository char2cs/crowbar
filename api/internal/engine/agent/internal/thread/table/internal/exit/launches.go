package exit

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type Launches interface {
	BeginLaunch(
		runnerID string,
	) (
		end func(),
	)
	Launching(
		runnerID string,
	) bool
	ReplacementPhase(
		threadID string,
	) model.Phase
}
