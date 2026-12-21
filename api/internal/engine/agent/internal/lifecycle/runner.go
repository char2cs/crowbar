package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/assemble"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render/site"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/failure"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/fork"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
)

type Runner interface {
	Start(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		string,
		error,
	)
	Open(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		string,
		error,
	)
	Spawn(
		ctx context.Context,
		threadID string,
		providerID string,
		in step.Input,
	) (
		string,
		error,
	)
}

func newRunner(
	deps Deps,
	shared pieces,
	transport apiserve.Transport,
	watchExit func(runnerID string, onExit func(lost string)) bool,
) spawnrun.Runner {
	prepared := prepare.NewPrepare(
		prepare.NewChecks(deps.Providers, deps.Contexts, deps.Following, deps.Ledger),
		site.NewSite(deps.Config.Home, deps.Dirs, deps.Paths).Resolve,
		deps.Descriptors,
		deps.Ledger,
		deps.Guard,
		deps.Materialize,
		shared.abandon,
	)
	assembled := assemble.NewAssemble(assemble.Deps{
		Plan:       deps.Plan,
		Render:     render.NewRender(deps.Config, deps.Tokens, deps.Paths, deps.HookURL, deps.PromptTexts).Render,
		BuildPlan:  render.NewPlanner(deps.Inject, deps.BinPath).Build,
		Transport:  transport,
		Injections: deps.Injections,
		Live:       deps.Live,
		Surfaces:   deps.Surfaces,
		Divide:     shared.divide,
		Abandon:    shared.abandon,
	})
	forked := fork.NewFork(fork.Deps{
		Terminal:  deps.Terminal,
		Conns:     deps.Conns,
		Live:      deps.Live,
		Exits:     deps.Exits,
		Abandon:   shared.abandon,
		Teardown:  shared.teardown,
		Push:      conn.NewPush(deps.Conns).Push,
		WatchConn: watchExit,
		Losses:    deps.Losses,
	})
	recorded := record.NewRecorder(record.Deps{
		Store:         deps.Ledger,
		Live:          deps.Live,
		Records:       deps.Records,
		Retirer:       deps.Retirer,
		Divide:        shared.divide,
		Wake:          deps.Wake,
		CommitCarried: deps.CommitCarried,
		Touch:         deps.Touch,
		Teardown:      shared.teardown,
		Exits:         deps.Exits,
	})
	launched := launch.NewLauncher(
		deps.Ledger, deps.Plan, forked.Run, recorded.Record, shared.abandon, deps.Injections,
	)
	failed := failure.NewFailure(deps.Ledger, deps.Live, deps.ClaimEnd, deps.Losses, deps.Touch)
	return spawnrun.NewRunner(spawnrun.Deps{
		Holds:       deps.Holds,
		Phases:      deps.Phases,
		Records:     deps.Records,
		Providers:   deps.Providers,
		Descriptors: deps.Descriptors,
		Prepare:     prepared.Run,
		Assemble:    assembled.Run,
		Launch:      launched.Run,
		Failure:     failed.Record,
	})
}
