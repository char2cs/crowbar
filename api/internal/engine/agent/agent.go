package agent

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Agent struct {
	stages      *stages
	threads     *Threads
	runs        *Runs
	attachments *Attachments
	runners     *Runners
	providers   *Providers
	feed        *Feed
	recovery    *Recover
	extension   *ExtensionThreads
	chats       *ChatReader
	retries     *CreateRetries
	moves       *DueMoves
	importer    *Importer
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
	parked := NewParkedReports(ports.ParkedOperations)
	records, err := thread.NewRecordStore(ctx, ports.DB, ports.Events, ports.Snapshots, ports.Emitter, parked.Parked)
	if err != nil {
		return nil, fmt.Errorf("agent: new: %w", err)
	}
	stage := newStages(ctx, ports, records)
	records.Subscribe(stage.snapshot.Changed)
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	stage.termwait.Run(background)
	ports.LedgerFeed.Subscribe(newLedgerSubscriber(stage, ports.Emitter, ports.DB).Changed)
	threads := newThreads(ports, stage)
	runs := newRuns(stage)
	return &Agent{
		stages:      stage,
		threads:     threads,
		runs:        runs,
		attachments: newAttachments(stage),
		runners:     newRunners(ports, stage),
		providers:   newProviders(stage),
		feed:        newFeed(stage),
		recovery:    newRecover(stage, parked),
		extension:   newExtensionThreads(ports, threads, runs),
		chats:       newChatReader(stage),
		retries:     newCreateRetries(threads),
		moves:       newDueMoves(ports, stage),
		importer:    newImporter(stage),
		warmStop:    func() {},
		stop:        stop,
	}, nil
}

func (a *Agent) Threads() *Threads {
	return a.threads
}

func (a *Agent) Runs() *Runs {
	return a.runs
}

func (a *Agent) Attachments() *Attachments {
	return a.attachments
}

func (a *Agent) Runners() *Runners {
	return a.runners
}

func (a *Agent) Providers() *Providers {
	return a.providers
}

func (a *Agent) Feed() *Feed {
	return a.feed
}

func (a *Agent) Recover() *Recover {
	return a.recovery
}

func (a *Agent) ExtensionThreads() *ExtensionThreads {
	return a.extension
}

func (a *Agent) ChatReader() *ChatReader {
	return a.chats
}

func (a *Agent) CreateRetries() *CreateRetries {
	return a.retries
}

func (a *Agent) DueMoves() *DueMoves {
	return a.moves
}

func (a *Agent) Importer() *Importer {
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
	a.stages.descriptors.LogAll(ctx)
}

func (a *Agent) Shutdown(
	ctx context.Context,
) error {
	a.stop()
	a.warmStop()
	a.warm.Wait()
	a.stages.live.table.ExitAll(model.AgentExitDaemonRestart)
	a.stages.live.background.Stop()
	a.stages.live.conns.CloseAll()
	a.stages.discovery.live.Close()
	return a.stages.records.Shutdown(ctx)
}
