package graph

import (
	"context"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/deliver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/relocate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/deadline"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/quietwatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func linkDelivery(
	ports port.Set,
	built *Built,
) {
	built.Native = live.NewNativeView(
		built.Live, built.Runner.Handover, built.Runner.Exits, ports.Terminal, ports.BinPath, ports.Ledger, built.Records.Get,
		built.Lifecycle.Transport.AttachArgv, built.Lifecycle.Transport.ForSurface, built.Lifecycle.Watch,
		relay.NewSnapshotTouch(&built.Changes),
	)
	built.Compact = relocate.NewCompactStages(
		built.Capabilities.Context.Of, ports.Ledger, built.Live.Table, built.Live.Conns, relay.NewSubmit(&built.Send),
	)
	built.Moves = relocate.NewMoveStages(
		ports.Ledger, ports.LedgerSweep, built.Records, ports.Emitter, ports.DB, built.Live.Holds, built.Live.Table,
		built.Live.Background, built.Runner.Closing.Quit, built.Thread, relay.NewSnapshotTouch(&built.Changes),
		built.Descriptors, lookup.NewOverrideCheck(built.Descriptors), built.Stop.Stale.Settle, built.Runner.Dirs,
		ports.Paths, ports.Home, built.Handed,
	)
	built.Sending = presence.NewRunning()
	built.Quiet = quiet.New(quiet.Deps{
		Ledger: ports.Ledger, Records: built.Records, Asked: built.Termwait.Wait, Owed: built.Handed.Owed,
		Sending: built.Sending.Is, Telemetry: built.Feeds.Telemetry.Get,
	})
	built.Watch = quietwatch.New(built.Quiet, exclusion.NewLocks(), built.Live.Background)
	built.Deadlines = newDeadlines(ports, built)
	built.Watch.Subscribe(built.Deadlines.Hold)
	built.Unviewed = live.NewUnviewedEnd(
		ports.Ledger, built.Live, built.Runner.Ending, built.Handed.Await, built.Records, built.Quiet,
	)
	built.Prompt = dispatch.NewPromptStages(
		built.Records, built.Following, built.Live.Holds, built.Live.Parks, built.Seals, ports.Ledger, ports.LedgerSweep, ports.Terminal,
		built.Live.Table, built.Live.Phases, built.Live.Conns, built.Live.Attached, built.Lookup, built.Agents, ports.Paths,
		built.Runner.Ending, built.Runner.Displacing, built.Terminal.Screens, built.Desk, built.Sigils,
		built.Injections, built.Feeds.Briefing, built.Thread, built.Provider.Choices, built.Termwait,
		built.Capabilities.Provider.LastActive, deliver.NewPromptHomes(ports.Home),
		deliver.NewPromptSpawner(built.Lifecycle.Runner), deliver.NewPromptLosses(built.Runner.Losses),
		deliver.NewPromptInterrupts(built.Stop.Interrupter), deliver.NewReviveCarrier,
	)
	built.Send.Bind(built.Prompt.Prompt.Send)
	built.Deliver.Bind(built.Prompt.Prompt.SendWithSwitch)
	built.Snapshot = watch.NewSnapshotStages(
		ports.Now().UnixMicro(), built.Records, ports.LedgerReader, built.Live.Phases, built.Termwait, built.Live.Table,
		built.Live.Attached, built.Feeds.Publishing.Announce,
	)
	built.Changes.Bind(built.Snapshot.Changes)
}

func newDeadlines(
	ports port.Set,
	built *Built,
) deadline.Limit {
	return deadline.New(deadline.Deps{
		Records: built.Records, Now: ports.Now, After: after, Expire: timedOut(built),
	})
}

func after(
	wait time.Duration,
	ring func(),
) func() {
	timer := time.AfterFunc(wait, ring)
	return func() { timer.Stop() }
}

func timedOut(
	built *Built,
) func(
	ctx context.Context,
	threadID string,
) {
	return func(
		ctx context.Context,
		threadID string,
	) {
		if err := built.Stop.Halt(ctx, threadID, turn.ReasonTimedOut); err != nil {
			slog.WarnContext(ctx, "agent: stop a chat whose time is up", "thread_id", threadID, "err", err)
		}
	}
}
