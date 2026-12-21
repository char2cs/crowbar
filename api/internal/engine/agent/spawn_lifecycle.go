package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/assemble"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/fork"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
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
	abandonValue := abandon.NewSpawnAbandon(live.conns, injections, live.surfaces, root.runner.dirs)
	divider := workdir.NewRunnerDivider(ports.Ledger)
	transport := apiserve.NewTransport(
		apiserve.NewStart(cfg, plan, live.conns, root.sessions.sessions, ports.BinPath),
		apiserve.NewSession(live.conns, root.runner.losses),
		apiserve.NewPump(
			apiTurnHooks{hook: root.ingest.hook},
			root.promptBasics.desk,
			root.agents,
			conn.NewConnlossHandler(live.conns),
		),
		plan,
		divider,
	)
	assemble := assemble.NewSpawnAssemble(
		plan,
		render.NewSpawnRender(cfg, spawnTokens{injector: root.spawn.injector}, ports.Paths, ports.HookURL, ports.PromptTexts),
		launch.NewSpawnPlanner(root.spawn.injector, ports.BinPath),
		transport,
		injections,
		live.table,
		live.surfaces,
		divider,
		abandonValue,
	)
	prepare := prepare.NewSpawnPrepare(
		prepare.NewSpawnChecks(root.provider.choices, threadContexts{handoff: root.feeds.handoff}, root.following, ports.Ledger),
		render.NewSpawnSite(ports.Home, root.runner.dirs, ports.Paths),
		lookup,
		ports.Ledger,
		root.promptBasics.sigils,
		attachmentText{paths: ports.Paths},
		abandonValue,
	)
	teardown := abandon.NewSpawnTeardown(ports.Terminal, live.conns)
	watch := conn.NewApiserveWatch(live.conns)
	fork := fork.NewSpawnFork(
		ports.Terminal,
		live.conns,
		live.table,
		root.runner.exits,
		abandonValue,
		teardown,
		apiserve.NewPush(live.conns),
		watch,
		root.runner.losses,
	)
	recorder := record.NewSpawnRecorder(
		ports.Ledger,
		live.table,
		root.records,
		root.runner.retirer,
		divider,
		root.termwait,
		threadSettings{thread: root.thread},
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
		prepare,
		assemble,
		spawnrun.NewSpawnLauncher(ports.Ledger, plan, fork, recorder, abandonValue, injections),
		spawnrun.NewSpawnFailure(ports.Ledger, live.table, root.runner.closing, root.runner.losses, touch),
	)}
}
