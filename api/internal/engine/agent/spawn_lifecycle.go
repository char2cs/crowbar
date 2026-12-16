package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type spawnLifecycle struct {
	runner    *lifecycle.SpawnRunner
	transport *lifecycle.ApiserveTransport
	watch     *lifecycle.ApiserveWatch
}

func newSpawnLifecycle(
	ports Ports,
	root *stages,
) spawnLifecycle {
	live := root.live
	touch := snapshotTouch{root: root}
	lookup := root.lookup
	cfg := lifecycle.SpawnConfig{
		Home:           ports.Home,
		DaemonHost:     ports.DaemonHost,
		CrowbarBin:     ports.CrowbarBin,
		NoAPITransport: ports.NoAPITransport,
	}
	plan := selectionPlan{resolver: lifecycle.NewSelectionResolver(newSelectionCatalog(), root.levels)}
	injections := injectionRecords{injections: root.promptBasics.injections}
	abandon := lifecycle.NewSpawnAbandon(live.conns, injections, live.surfaces, root.runner.dirs)
	divider := lifecycle.NewRunnerDivider(ports.Ledger)
	transport := lifecycle.NewApiserveTransport(
		lifecycle.NewApiserveStart(cfg, plan, live.conns, root.sessions.sessions, ports.BinPath),
		lifecycle.NewApiserveSession(live.conns, root.runner.losses),
		lifecycle.NewApiservePump(
			apiTurnHooks{hook: root.ingest.hook},
			root.promptBasics.desk,
			root.agents,
			lifecycle.NewConnlossHandler(live.conns),
		),
		plan,
		divider,
	)
	assemble := lifecycle.NewSpawnAssemble(
		plan,
		lifecycle.NewSpawnRender(cfg, spawnTokens{injector: root.spawn.injector}, ports.Paths, ports.HookURL, ports.PromptTexts),
		lifecycle.NewSpawnPlanner(root.spawn.injector, ports.BinPath),
		transport,
		injections,
		live.table,
		live.surfaces,
		divider,
		abandon,
	)
	prepare := lifecycle.NewSpawnPrepare(
		lifecycle.NewSpawnChecks(root.provider.choices, threadContexts{handoff: root.feeds.handoff}, root.following, ports.Ledger),
		lifecycle.NewSpawnSite(ports.Home, root.runner.dirs, ports.Paths),
		lookup,
		ports.Ledger,
		root.promptBasics.sigils,
		attachmentText{paths: ports.Paths},
		abandon,
	)
	teardown := lifecycle.NewSpawnTeardown(ports.Terminal, live.conns)
	watch := lifecycle.NewApiserveWatch(live.conns)
	fork := lifecycle.NewSpawnFork(
		ports.Terminal,
		live.conns,
		live.table,
		root.runner.exits,
		abandon,
		teardown,
		lifecycle.NewApiservePush(live.conns),
		watch,
		root.runner.losses,
	)
	recorder := lifecycle.NewSpawnRecorder(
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
	return spawnLifecycle{transport: transport, watch: watch, runner: lifecycle.NewSpawnRunner(
		live.holds,
		live.phases,
		root.records,
		root.provider.choices,
		lookup,
		prepare,
		assemble,
		lifecycle.NewSpawnLauncher(ports.Ledger, plan, fork, recorder, abandon, injections),
		lifecycle.NewSpawnFailure(ports.Ledger, live.table, root.runner.ender, root.runner.losses, touch),
	)}
}
