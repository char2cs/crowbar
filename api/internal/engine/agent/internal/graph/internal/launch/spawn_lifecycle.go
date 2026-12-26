package launch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

func NewSpawnLifecycle(
	config environment.Config,
	bin env.BinPath,
	history ledgerport.Ledger,
	paths env.Paths,
	terminal terminalport.Host,
	hookURL hook.URL,
	texts prompt.Texts,
	agents port.HookAgents,
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	live table.Table[runnerexit.Exit],
	surfaces presence.Surfaces,
	holds lease.Holds,
	phases progress.Phases,
	touch progress.Snapshots,
	records supplier.Records,
	following supplier.Records,
	providers supplier.Providers,
	descriptors supplier.Descriptors,
	briefing handoff.Handoff,
	injections supplier.Injections,
	levels permission.Levels,
	injector mcpinject.Injector,
	dirs runnerdep.Dirs,
	losses runnerdep.Losses,
	exits runnerdep.Exits,
	retirer runnerdep.TurnRetirer,
	origin func(
		threadID string,
		providerID string,
		relayID string,
	) protocol.ApidriverOrigin,
	ingest deadletter.IngestHook,
	await func(
		ctx context.Context,
		askID string,
	) (
		stdout []byte,
		err error,
	),
	guard func(
		chars []string,
		escape string,
		threadID string,
		text string,
	) string,
	claimEnd func(
		runnerID string,
	) (
		claim table.Claim[runnerexit.Exit],
		ok bool,
	),
	wake func(),
	commitCarried func(
		ctx context.Context,
		threadID string,
		model string,
		effort string,
	) error,
) (
	lifecycle.Spawn,
	error,
) {
	plan := selectionPlan{resolver: permission.NewSelectionResolver(lookup.NewSelectionCatalog(), levels)}
	return lifecycle.New(lifecycle.Deps{
		Config:        config,
		BinPath:       bin,
		Ledger:        history,
		Paths:         paths,
		Terminal:      terminal,
		HookURL:       hookURL,
		PromptTexts:   texts,
		Agents:        agents,
		Conns:         conns,
		Live:          live,
		Surfaces:      surfaces,
		Holds:         holds,
		Phases:        phases,
		Touch:         touch,
		Records:       records,
		Following:     following,
		Providers:     providers,
		Descriptors:   descriptors,
		Contexts:      threadContexts{handoff: briefing},
		Injections:    injections,
		Plan:          plan,
		Tokens:        spawnTokens{injector: injector},
		Dirs:          dirs,
		Losses:        losses,
		Exits:         exits,
		Retirer:       retirer,
		Origin:        origin,
		Hook:          apiTurnHooks{hook: ingest}.Hook,
		Await:         await,
		Guard:         guard,
		Materialize:   attachmentText{paths: paths}.Materialize,
		Inject:        injector.Inject,
		ClaimEnd:      claimEnd,
		Wake:          wake,
		CommitCarried: commitCarried,
	})
}
