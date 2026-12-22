package attachment

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type DetachDeps struct {
	Live              table.Table[runnerexit.Exit]
	Attached          binding.Attached[*spawn.AliasDescriptor]
	Surfaces          presence.Surfaces
	Running           presence.Running
	Phases            progress.Phases
	Terminal          terminal.Host
	ForSurface        func(ctx context.Context, runnerID string, d *spawn.AliasDescriptor, tctx template.Values, resumeContext, storedSurface string) (attachArgv []string, err error)
	WatchExit         func(runnerID string, onExit func(lost string)) bool
	ExitUnlessAnother func(ctx context.Context, runnerID string)
	Exits             runnerdep.Exits
}
