package graph

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func linkRunner(
	ports port.Set,
	built *Built,
) (
	err error,
) {
	built.Runner = runner.NewRunner(
		built.Ingest.Exiting, ports.Ledger, built.Live.Table, built.Live.Conns, built.Live.Attached, built.Live.Surfaces,
		built.Live.Locks, ports.Terminal, relay.NewInjectionRecords(built.Injections, built.Spawn.Injector, ports.LedgerOwners),
		built.Desk.ReleaseRunner, relay.NewSnapshotTouch(&built.Changes),
	)
	built.Stop = runner.NewStopStages(
		ports.Ledger, ports.LedgerSweep, built.Live.Table, built.Live.Conns, built.Lookup, ports.Terminal,
		built.Terminal.BracketedPaste.BracketedPaste, built.Ingest.Watching.LiveDiff, built.Runner.Ending,
		built.Live.Background, built.Live.Parks, built.Live.Locks, built.Live.Phases,
		relay.NewSnapshotTouch(&built.Changes),
	)
	built.Stopper.Bind(built.Stop.Thread)
	built.Sessions = session.NewResumeSessions(
		ports.Ledger, ports.LedgerOwners, built.Live.Table, built.Live.Background, built.Runner.Ending, built.Runner.Retirer,
		built.Agents, relay.NewSnapshotTouch(&built.Changes),
	)
	built.Resuming.Bind(built.Sessions)
	built.Lifecycle, err = launch.NewSpawnLifecycle(
		environment.Config{
			Home:           ports.Home,
			DaemonHost:     ports.DaemonHost,
			CrowbarBin:     ports.CrowbarBin,
			NoAPITransport: ports.NoAPITransport,
		},
		ports.BinPath, ports.Ledger, ports.Paths, ports.Terminal, ports.HookURL, ports.PromptTexts, built.Agents,
		built.Live.Conns, built.Live.Table, built.Live.Surfaces, built.Live.Holds, built.Live.Phases,
		relay.NewSnapshotTouch(&built.Changes), built.Records, built.Following, built.Provider.Choices, built.Lookup,
		built.Feeds.Handoff, relay.NewInjectionRecords(built.Injections, built.Spawn.Injector, ports.LedgerOwners), built.Levels, built.Spawn.Injector,
		built.Runner.Dirs, built.Runner.Losses, built.Runner.Exits, built.Runner.Retirer, built.Sessions.Origin,
		built.Ingest.Hook, built.Desk.Await, built.Sigils.Guard, built.Runner.Closing.ClaimEnd,
		built.Termwait.Wake, built.Thread.SetSelection,
	)
	if err != nil {
		return fmt.Errorf("agent: spawn lifecycle: %w", err)
	}
	built.Switching = runner.NewSwitchStages(
		ports.Ledger, ports.LedgerReader, built.Live.Table, built.Live.Holds, built.Live.Phases, built.Stop.Stale.Settle,
		built.Provider.Choices, built.Lookup, built.Feeds.Windowing, built.Handed.Owes, built.Runner.Displacing,
		built.Lifecycle.Runner.Spawn, built.Thread.SetSurface, built.Capabilities.Provider, built.Records,
	)
	return nil
}
