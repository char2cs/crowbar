package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

func newSpawnLifecycle(
	ports Ports,
	root *stages,
) (
	lifecycle.Spawn,
	error,
) {
	live := root.live
	plan := selectionPlan{resolver: permission.NewSelectionResolver(lookup.NewSelectionCatalog(), root.levels)}
	return lifecycle.New(lifecycle.Deps{
		Config: environment.Config{
			Home:           ports.Home,
			DaemonHost:     ports.DaemonHost,
			CrowbarBin:     ports.CrowbarBin,
			NoAPITransport: ports.NoAPITransport,
		},
		BinPath:       ports.BinPath,
		Ledger:        ports.Ledger,
		Paths:         ports.Paths,
		Terminal:      ports.Terminal,
		HookURL:       ports.HookURL,
		PromptTexts:   ports.PromptTexts,
		Agents:        root.agents,
		Conns:         live.conns,
		Live:          live.table,
		Surfaces:      live.surfaces,
		Holds:         live.holds,
		Phases:        live.phases,
		Touch:         relay.NewSnapshotTouch(&root.changes),
		Records:       root.records,
		Following:     root.following,
		Providers:     root.provider.choices,
		Descriptors:   root.lookup,
		Contexts:      threadContexts{handoff: root.feeds.handoff},
		Injections:    relay.NewInjectionRecords(root.promptBasics.injections),
		Plan:          plan,
		Tokens:        spawnTokens{injector: root.spawn.injector},
		Dirs:          root.runner.dirs,
		Losses:        root.runner.losses,
		Exits:         root.runner.exits,
		Retirer:       root.runner.retirer,
		Origin:        root.sessions.sessions.Origin,
		Hook:          apiTurnHooks{hook: root.ingest.hook}.Hook,
		Await:         root.promptBasics.desk.Await,
		Guard:         root.promptBasics.sigils.Guard,
		Materialize:   attachmentText{paths: ports.Paths}.Materialize,
		Inject:        root.spawn.injector.Inject,
		ClaimEnd:      root.runner.closing.ClaimEnd,
		Wake:          root.termwait.Wake,
		CommitCarried: root.thread.SetSelection,
	})
}
