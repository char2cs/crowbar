package exit

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
)

type Forget interface {
	Forget(
		runnerID string,
	)
}

type forget struct {
	injections spawnport.SpawnInjections
	surfaces   *presence.Surfaces
	answers    runner.AnswerReleaser
}

func NewForget(
	injections spawnport.SpawnInjections,
	surfaces *presence.Surfaces,
	answers runner.AnswerReleaser,
) Forget {
	return &forget{injections: injections, surfaces: surfaces, answers: answers}
}

func (f *forget) Forget(
	runnerID string,
) {
	f.injections.Forget(runnerID)
	f.surfaces.Drop(runnerID)
	f.answers.ReleaseRunner(runnerID)
}
