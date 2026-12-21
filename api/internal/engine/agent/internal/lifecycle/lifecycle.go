package lifecycle

import (
	"context"
	"fmt"
	"reflect"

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
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type pieces struct {
	abandon  func(ctx context.Context, runnerID string, site spawnsite.SpawnPaths)
	divide   func(ctx context.Context, threadID, kind, detail string)
	teardown func(ctx context.Context, threadID, runnerID, terminalSessionID string, cause error) error
}

func New(
	deps Deps,
) (
	Spawn,
	error,
) {
	if err := bound(deps); err != nil {
		return Spawn{}, err
	}
	shared := pieces{
		abandon:  abandon.NewSpawnAbandon(deps.Conns, deps.Injections, deps.Surfaces, deps.Dirs).Abandon,
		divide:   workdir.NewRunnerDivider(deps.Ledger).Divide,
		teardown: abandon.NewSpawnTeardown(deps.Terminal, deps.Conns).Teardown,
	}
	transport := newTransport(deps, shared)
	watch := conn.NewApiserveWatch(deps.Conns)
	return Spawn{Runner: newRunner(deps, shared, transport, watch.Exit), Transport: transport, Watch: watch.Exit}, nil
}

func newTransport(
	deps Deps,
	shared pieces,
) apiserve.Transport {
	return apiserve.NewTransport(
		startup.NewStart(deps.Config, deps.Plan, deps.Conns, deps.Origin, forkApiserve(deps.BinPath)),
		startup.NewSession(deps.Conns, deps.Losses),
		relay.NewPump(deps.Hook, deps.Await, deps.Agents, conn.NewLossHandler(deps.Conns).Lost),
		deps.Plan,
		shared.divide,
	)
}

func newRunner(
	deps Deps,
	shared pieces,
	transport apiserve.Transport,
	watchExit func(runnerID string, onExit func(lost string)) bool,
) spawnrun.SpawnRunner {
	prepared := prepare.NewSpawnPrepare(
		prepare.NewSpawnChecks(deps.Providers, deps.Contexts, deps.Following, deps.Ledger),
		site.NewSpawnSite(deps.Config.Home, deps.Dirs, deps.Paths).Resolve,
		deps.Descriptors,
		deps.Ledger,
		deps.Guard,
		deps.Materialize,
		shared.abandon,
	)
	assembled := assemble.NewSpawnAssemble(
		deps.Plan,
		render.NewSpawnRender(deps.Config, deps.Tokens, deps.Paths, deps.HookURL, deps.PromptTexts).Render,
		render.NewSpawnPlanner(deps.Inject, deps.BinPath).Build,
		transport,
		deps.Injections,
		deps.Live,
		deps.Surfaces,
		shared.divide,
		shared.abandon,
	)
	forked := fork.NewSpawnFork(
		deps.Terminal, deps.Conns, deps.Live, deps.Exits, shared.abandon, shared.teardown,
		conn.NewPush(deps.Conns).Push, watchExit, deps.Losses,
	)
	recorded := record.NewSpawnRecorder(
		deps.Ledger, deps.Live, deps.Records, deps.Retirer, shared.divide, deps.Wake, deps.CommitCarried,
		deps.Touch, shared.teardown, deps.Exits,
	)
	launched := launch.NewSpawnLauncher(
		deps.Ledger, deps.Plan, forked.Run, recorded.Record, shared.abandon, deps.Injections,
	)
	failed := failure.NewSpawnFailure(deps.Ledger, deps.Live, deps.ClaimEnd, deps.Losses, deps.Touch)
	return spawnrun.NewSpawnRunner(
		deps.Holds, deps.Phases, deps.Records, deps.Providers, deps.Descriptors,
		prepared.Run, assembled.Run, launched.Run, failed.Record,
	)
}

func forkApiserve(
	bin port.BinPath,
) func([]string) (func(), protocol.JSONRPCStdio, error) {
	return func(
		argv []string,
	) (
		func(),
		protocol.JSONRPCStdio,
		error,
	) {
		return apiproc.ForkApiserve(bin, argv)
	}
}

func bound(
	deps Deps,
) error {
	fields := reflect.ValueOf(deps)
	for i := range fields.NumField() {
		switch fields.Field(i).Kind() {
		case reflect.Func, reflect.Interface, reflect.Pointer, reflect.Map, reflect.Slice:
			if fields.Field(i).IsNil() {
				return fmt.Errorf("lifecycle: dependency %s is not bound", fields.Type().Field(i).Name)
			}
		}
	}
	return nil
}
