package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup/limit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/engagement"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/extension"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/importer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/installation"
	providers "github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/recovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/relocation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/run"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/failer"
)

func newServices(
	ports Ports,
	stage *graph.Built,
	parked due.ParkedReports,
) *Agent {
	reader := thread.New(thread.Deps{
		Thread:  stage.Thread,
		Records: stage.Records,
		Running: stage.Live.Running,
		Offset:  ports.ThreadOffset,
	})
	writer := edit.New(edit.Deps{
		Thread:    stage.Thread,
		Stop:      stage.Stop.Thread,
		Selection: stage.Prompt.Prompt,
		Native:    stage.Native,
		Table:     stage.Live.Table,
		Attached:  stage.Live.Attached,
	})
	relocator := relocation.New(relocation.Deps{
		Request: stage.Moves.Request,
		Cancel:  stage.Stop.Moves,
		Thread:  stage.Thread,
	})
	runs := newRuns(stage)
	return &Agent{
		ThreadReader:    reader,
		ThreadEditor:    writer,
		ThreadRelocator: relocator,
		Runs:            runs,
		Attachments:     attachment.New(attachment.Deps{Files: stage.Spawn.Attachments}),
		Runners:         newRunners(ports, stage),
		Providers:       newProviders(stage),
		Descriptors: installation.New(installation.Deps{
			Gate:    stage.Provider.Gate,
			Choices: stage.Provider.Choices,
			Models:  stage.Discovery.Inventory,
			Runners: stage.Live.Table,
		}),
		Feed:       newFeed(stage),
		ChatReader: feed.NewChatReader(stage.Records, stage.Transcript.Turns),
		Engagement: engagement.New(stage.Thread, stage.Transcript.Turns, ports.Ledger, stage.Seals, stage.Records, stage.Quiet),
		Recover:    newRecover(stage, parked),
		DueMoves:   due.New(due.Deps{Ledger: ports.Ledger, Sweep: ports.LedgerSweep, Records: stage.Records}),
		ExtensionThreads: extension.New(extension.Deps{
			Reader:    reader,
			Writer:    writer,
			Relocator: relocator,
			Runs:      runs,
			Ledger:    ports.LedgerSummaries,
			Folders:   ports.ThreadFolders,
			Owned:     ports.OwnedFolders,
		}),
		Background: newBackground(ports, stage, writer, runs),
		Importer:   importer.New(importer.Deps{Thread: stage.Thread}),
		ToolLimits: limit.New(stage.Descriptors),
	}
}

func newRuns(
	stage *graph.Built,
) run.Run {
	return run.New(run.Deps{
		Prompt:     stage.Prompt.Prompt,
		Answer:     stage.Prompt.Answer,
		WaitAnswer: stage.Prompt.TermwaitAnswer,
		Stop:       stage.Stop.Thread,
		Kill:       stage.Stop.Kill,
		ShellStop:  stage.Compact.Shellstop,
		Resume:     stage.Switching.Resume,
		Switching:  stage.Switching.Provider,
		Compact:    stage.Compact.Compact,
		Unviewed:   stage.Unviewed,
		Ingest:     stage.Ingest.Committing,
	})
}

func newRunners(
	ports Ports,
	stage *graph.Built,
) runner.Runner {
	return runner.New(runner.Deps{
		Injector: stage.Spawn.Injector,
		Hook:     stage.Ingest.Hook,
		Lookup:   lookup.NewRunners(stage.Live.Table, ports.LedgerOwners, lookup.NewPresence(stage.Records.Get)),
		Owners:   ports.LedgerOwners,
		Records:  stage.Records,
		Tools:    stage.Provider.Choices,
	})
}

func newProviders(
	stage *graph.Built,
) providers.Provider {
	return providers.New(providers.Deps{
		Offers:      stage.Provider.Offers,
		Choices:     stage.Provider.Choices,
		Defaults:    stage.Provider.Defaults,
		Live:        stage.Discovery.Live,
		Manifest:    stage.Discovery.Manifest,
		Records:     stage.Records,
		Descriptors: stage.Lookup,
		Slash:       stage.Discovery.Slash,
	})
}

func newFeed(
	stage *graph.Built,
) feed.Feed {
	return feed.New(feed.Deps{
		Threads:   stage.Snapshot.Threads,
		Streaming: stage.Feeds.Streaming,
		Reading:   stage.Feeds.Reading,
		Telemetry: stage.Feeds.Telemetry,
		Handoff:   stage.Feeds.Handoff,
		Surface:   stage.Capabilities.Telemetry,
	})
}

func newRecover(
	stage *graph.Built,
	parked due.ParkedReports,
) recovery.Recover {
	return recovery.New(recovery.Deps{
		Thread:    stage.Thread,
		Reconcile: stage.Moves.Reconcile,
		Moves:     stage.Moves.Watch,
		Prompt:    stage.Prompt.Prompt,
		Records:   stage.Records,
		Parked:    parked,
	})
}

func newBackground(
	ports Ports,
	stage *graph.Built,
	writer edit.Writer,
	runs run.Run,
) background.Chats {
	return background.New(background.Deps{
		Starting: background.StartingDeps{
			Keys: stage.Claims, Records: stage.Records, Writer: writer, Runs: runs,
			Providers: stage.Provider.Choices, Failer: failer.New(failer.Deps{Records: stage.Records}),
			Ledger: ports.Ledger, Folders: ports.OwnedFolders, Paths: ports.Placement, Roots: ports.PlacementFolders,
			Judge: stage.Quiet, Sending: stage.Sending, Arm: stage.Deadlines.Arm, Halt: stage.Stop.Halt,
			Changed: stage.Watch.Changed,
		},
		Reading: background.ReadingDeps{
			Records: stage.Records, Ledger: ports.Ledger, Turns: stage.Transcript.Turns,
			Providers: stage.Provider.Choices, Judge: stage.Quiet,
		},
	})
}
