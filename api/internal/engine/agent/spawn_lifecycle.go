package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/startup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/assemble"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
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

type spawnLifecycle struct {
	runner    spawnrun.SpawnRunner
	transport apiserve.Transport
	watch     conn.ApiserveWatch
}

func newSpawnLifecycle(
	ports Ports,
	root *stages,
) spawnLifecycle {
	live := root.live
	touch := snapshotTouch{root: root}
	lookup := root.lookup
	cfg := spawnsite.SpawnConfig{
		Home:           ports.Home,
		DaemonHost:     ports.DaemonHost,
		CrowbarBin:     ports.CrowbarBin,
		NoAPITransport: ports.NoAPITransport,
	}
	plan := selectionPlan{resolver: permission.NewSelectionResolver(newSelectionCatalog(), root.levels)}
	injections := injectionRecords{injections: root.promptBasics.injections}
	abandonValue := abandon.NewSpawnAbandon(live.conns, injections, live.surfaces, root.runner.dirs).Abandon
	divider := workdir.NewRunnerDivider(ports.Ledger).Divide
	transport := apiserve.NewTransport(
		startup.NewStart(cfg, plan, live.conns, root.sessions.sessions.Origin, forkApiserve(ports.BinPath)),
		startup.NewSession(live.conns, root.runner.losses),
		relay.NewPump(
			apiTurnHooks{hook: root.ingest.hook}.Hook,
			root.promptBasics.desk.Await,
			root.agents,
			conn.NewLossHandler(live.conns).Lost,
		),
		plan,
		divider,
	)
	assemble := assemble.NewSpawnAssemble(
		plan,
		render.NewSpawnRender(cfg, spawnTokens{injector: root.spawn.injector}, ports.Paths, ports.HookURL, ports.PromptTexts).Render,
		render.NewSpawnPlanner(root.spawn.injector.Inject, ports.BinPath).Build,
		transport,
		injections,
		live.table,
		live.surfaces,
		divider,
		abandonValue,
	)
	prepare := prepare.NewSpawnPrepare(
		prepare.NewSpawnChecks(root.provider.choices, threadContexts{handoff: root.feeds.handoff}, root.following, ports.Ledger),
		site.NewSpawnSite(ports.Home, root.runner.dirs, ports.Paths).Resolve,
		lookup,
		ports.Ledger,
		root.promptBasics.sigils.Guard,
		attachmentText{paths: ports.Paths}.Materialize,
		abandonValue,
	)
	teardown := abandon.NewSpawnTeardown(ports.Terminal, live.conns).Teardown
	watch := conn.NewApiserveWatch(live.conns)
	forked := fork.NewSpawnFork(
		ports.Terminal,
		live.conns,
		live.table,
		root.runner.exits,
		abandonValue,
		teardown,
		conn.NewPush(live.conns).Push,
		watch.Exit,
		root.runner.losses,
	)
	recorder := record.NewSpawnRecorder(
		ports.Ledger,
		live.table,
		root.records,
		root.runner.retirer,
		divider,
		root.termwait.Wake,
		threadSettings{thread: root.thread}.Commit,
		touch,
		teardown,
		root.runner.exits,
	)
	return spawnLifecycle{transport: transport, watch: watch, runner: spawnrun.NewSpawnRunner(
		live.holds,
		live.phases,
		root.records,
		root.provider.choices,
		lookup,
		prepare.Run,
		assemble.Run,
		launch.NewSpawnLauncher(ports.Ledger, plan, forked.Run, recorder.Record, abandonValue, injections).Run,
		failure.NewSpawnFailure(ports.Ledger, live.table, root.runner.closing.ClaimEnd, root.runner.losses, touch).Record,
	)}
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
