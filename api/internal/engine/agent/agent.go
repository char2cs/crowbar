package agent

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/recovery"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/importer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/due"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/run"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/feed"

	providers "github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/provider"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/attachment"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
)

type Agent struct {
	stages      *graph.Built
	threads     *Threads
	runs        run.Run
	attachments attachment.Attachment
	runners     runner.Runner
	providers   providers.Provider
	feed        feed.Feed
	recovery    recovery.Recover
	extension   *ExtensionThreads
	chats       feed.ChatReader
	moves       due.Moves
	importer    importer.Importer
	warm        sync.WaitGroup
	warmStop    context.CancelFunc
	stop        context.CancelFunc
}

func New(
	ctx context.Context,
	ports Ports,
) (
	agent *Agent,
	err error,
) {
	parked := due.NewParkedReports(ports.ParkedOperations)
	records, err := store.New(ctx, ports.DB, ports.Events, ports.Snapshots, ports.Emitter, parked.Parked)
	if err != nil {
		return nil, fmt.Errorf("agent: new: %w", err)
	}
	stage, err := graph.Build(ctx, ports, records)
	if err != nil {
		return nil, fmt.Errorf("agent: new: %w", err)
	}
	records.Subscribe(stage.Snapshot.Changes.Changed)
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	stage.Termwait.Run(background)
	ports.LedgerFeed.Subscribe(recovery.NewLedgerSubscriber(
		stage.Snapshot.Changes,
		stage.Feeds.Publishing,
		stage.Unviewed,
		stage.Moves.Watch,
		stage.Live.Running,
		ports.Emitter,
		ports.DB,
	))
	threads := newThreads(ports, stage)
	runs := run.New(run.Deps{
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
	return &Agent{
		stages:      stage,
		threads:     threads,
		runs:        runs,
		attachments: attachment.New(attachment.Deps{Files: stage.Spawn.Attachments}),
		runners: runner.New(runner.Deps{
			Injector: stage.Spawn.Injector,
			Hook:     stage.Ingest.Hook,
			Desk:     stage.Desk,
			Lookup:   lookup.NewRunners(stage.Live.Table, ports.LedgerOwners, lookup.NewPresence(stage.Records.Get)),
			Owners:   ports.LedgerOwners,
			Records:  stage.Records,
		}),
		providers: providers.New(providers.Deps{
			Offers:      stage.Provider.Offers,
			Choices:     stage.Provider.Choices,
			Defaults:    stage.Provider.Defaults,
			Gate:        stage.Provider.Gate,
			Live:        stage.Discovery.Live,
			Manifest:    stage.Discovery.Manifest,
			Records:     stage.Records,
			Descriptors: stage.Lookup,
			Slash:       stage.Discovery.Slash,
		}),
		feed: feed.New(feed.Deps{
			Threads:   stage.Snapshot.Threads,
			Streaming: stage.Feeds.Streaming,
			Reading:   stage.Feeds.Reading,
			Telemetry: stage.Feeds.Telemetry,
			Handoff:   stage.Feeds.Handoff,
			Surface:   stage.Capabilities.Telemetry,
		}),
		recovery: recovery.New(recovery.Deps{
			Thread:    stage.Thread,
			Reconcile: stage.Moves.Reconcile,
			Moves:     stage.Moves.Watch,
			Prompt:    stage.Prompt.Prompt,
			Records:   stage.Records,
			Parked:    parked,
		}),
		extension: newExtensionThreads(ports, threads, runs),
		chats:     feed.NewChatReader(stage.Records, stage.Transcript.Turns),
		moves:     due.New(due.Deps{Ledger: ports.Ledger, Records: stage.Records}),
		importer:  importer.New(importer.Deps{Thread: stage.Thread}),
		warmStop:  func() {},
		stop:      stop,
	}, nil
}

func (a *Agent) Threads() *Threads {
	return a.threads
}

func (a *Agent) Runs() run.Run {
	return a.runs
}

func (a *Agent) Attachments() attachment.Attachment {
	return a.attachments
}

func (a *Agent) Runners() runner.Runner {
	return a.runners
}

func (a *Agent) Providers() providers.Provider {
	return a.providers
}

func (a *Agent) Feed() feed.Feed {
	return a.feed
}

func (a *Agent) Recover() recovery.Recover {
	return a.recovery
}

func (a *Agent) ExtensionThreads() *ExtensionThreads {
	return a.extension
}

func (a *Agent) ChatReader() feed.ChatReader {
	return a.chats
}

func (a *Agent) DueMoves() due.Moves {
	return a.moves
}

func (a *Agent) Importer() importer.Importer {
	return a.importer
}

func (a *Agent) WarmCatalog(
	ctx context.Context,
) {
	warm, stop := context.WithCancel(context.WithoutCancel(ctx))
	a.warmStop = stop
	a.warm.Go(func() {
		if _, err := a.providers.List(warm); err != nil && warm.Err() == nil {
			slog.WarnContext(warm, "agent: model discovery warmup", "err", err)
		}
	})
}

func (a *Agent) LogDescriptorFindings(ctx context.Context) {
	a.stages.Descriptors.LogAll(ctx)
}

func (a *Agent) Shutdown(
	ctx context.Context,
) error {
	a.stop()
	a.warmStop()
	a.warm.Wait()
	a.stages.Live.Table.ExitAll(model.AgentExitDaemonRestart)
	a.stages.Live.Background.Stop()
	a.stages.Live.Conns.CloseAll()
	a.stages.Discovery.Live.Close()
	return a.stages.Records.Shutdown(ctx)
}
