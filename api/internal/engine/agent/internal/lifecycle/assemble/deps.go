package assemble

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type Deps struct {
	Plan       step.SelectionPlan
	Render     func(in environment.Context) (template.Values, bool)
	BuildPlan  func(d *spawn.AliasDescriptor, tctx template.Values, steps []spawn.Step, attachArgv []string) (*modelspawn.Plan, error)
	Transport  Transport
	Inject     func(ctx context.Context, req mcpinject.Request) (mcpinject.Injection, error)
	Injections supplier.Injections
	Live       table.Table[runnerexit.Exit]
	Require    func(ctx context.Context, providerID string) error
	Surfaces   presence.Surfaces
	Divide     func(ctx context.Context, threadID, kind, detail string)
	Abandon    func(ctx context.Context, runnerID string, site environment.Paths)
}
