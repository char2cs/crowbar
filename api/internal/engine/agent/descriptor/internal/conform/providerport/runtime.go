package providerport

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/serve"
)

type Runtime struct {
	Spawner  SpawnPlanner
	Screens  ScreenMatcher
	Hooks    HookParser
	Resumes  serve.Resumer
	Argv     serve.Argver
	Serving  serve.Opener
	Versions serve.VersionChecker
}
