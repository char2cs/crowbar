package exit

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Forget struct {
	injections spawnport.SpawnInjections
	surfaces   *thread.LiveSurfaces
	answers    runner.AnswerReleaser
}

func NewForget(
	injections spawnport.SpawnInjections,
	surfaces *thread.LiveSurfaces,
	answers runner.AnswerReleaser,
) *Forget {
	return &Forget{injections: injections, surfaces: surfaces, answers: answers}
}

func (f *Forget) Forget(
	runnerID string,
) {
	f.injections.Forget(runnerID)
	f.surfaces.Drop(runnerID)
	f.answers.ReleaseRunner(runnerID)
}
