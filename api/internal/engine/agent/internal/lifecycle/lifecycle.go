package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/startup"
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
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

func New(
	deps Deps,
) (
	Spawn,
	error,
) {
	if err := bound(deps); err != nil {
		return Spawn{}, err
	}
	transport := newTransport(deps)
	watch := conn.NewApiserveWatch(deps.Conns)
	return Spawn{Runner: newRunner(deps, transport, watch.Exit), Transport: transport, Watch: watch.Exit}, nil
}

func newTransport(
	deps Deps,
) apiserve.Transport {
	return apiserve.NewTransport(
		startup.NewStart(deps.Config, deps.Plan, deps.Conns, deps.Origin, forkApiserve(deps.BinPath)),
		startup.NewSession(deps.Conns, deps.Losses),
		relay.NewPump(deps.Hook, deps.Agents, conn.NewLossHandler(deps.Conns).Lost),
		deps.Plan,
		workdir.NewRunnerDivider(deps.Ledger).Divide,
	)
}

func forkApiserve(
	bin env.BinPath,
) func(argv, environ []string) (func(), protocol.JSONRPCStdio, error) {
	return func(
		argv []string,
		environ []string,
	) (
		func(),
		protocol.JSONRPCStdio,
		error,
	) {
		return apiproc.ForkApiserve(bin, argv, environ)
	}
}

func newRunner(
	deps Deps,
	transport apiserve.Transport,
	watchExit func(runnerID string, onExit func(lost string)) bool,
) spawnrun.Runner {
	abandoning := abandon.NewAbandon(deps.Conns, deps.Injections, deps.Surfaces, deps.Dirs).Abandon
	divide := workdir.NewRunnerDivider(deps.Ledger).Divide
	teardown := abandon.NewTeardown(deps.Terminal, deps.Conns).Teardown
	prepared := prepare.NewPrepare(
		prepare.NewChecks(deps.Providers, deps.Contexts, deps.Following, deps.Ledger),
		site.NewSite(deps.Config.Home, deps.Dirs, deps.Paths).Resolve,
		deps.Descriptors,
		deps.Ledger,
		deps.Guard,
		deps.Materialize,
		abandoning,
	)
	assembled := assemble.NewAssemble(assemble.Deps{
		Plan:       deps.Plan,
		Render:     render.NewRender(deps.Config, deps.Tokens, deps.Paths, deps.HookURL, deps.PromptTexts).Render,
		BuildPlan:  render.NewPlanner(deps.BinPath).Build,
		Inject:     deps.Inject,
		Transport:  transport,
		Injections: deps.Injections,
		Live:       deps.Live,
		Require:    deps.Providers.RequireEnabled,
		Surfaces:   deps.Surfaces,
		Divide:     divide,
		Abandon:    abandoning,
	})
	forked := fork.NewFork(fork.Deps{
		Terminal:  deps.Terminal,
		Conns:     deps.Conns,
		Live:      deps.Live,
		Exits:     deps.Exits,
		Abandon:   abandoning,
		Teardown:  teardown,
		Push:      conn.NewPush(deps.Conns).Push,
		WatchConn: watchExit,
		Losses:    deps.Losses,
	})
	recorded := record.NewRecord(record.Deps{
		Store:         deps.Ledger,
		Live:          deps.Live,
		Records:       deps.Records,
		Retirer:       deps.Retirer,
		Divide:        divide,
		Wake:          deps.Wake,
		CommitCarried: deps.CommitCarried,
		Touch:         deps.Touch,
		Teardown:      teardown,
		Exits:         deps.Exits,
	})
	launched := launch.NewLaunch(
		deps.Ledger, deps.Plan, forked.Run, recorded.Record, abandoning, deps.Injections, failure.BeforeLaunch,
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
