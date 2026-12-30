package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup/limit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/engagement"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/extension"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/relocation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/thread"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/recovery"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/importer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/due"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/run"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/feed"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/installation"
	providers "github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/provider"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/attachment"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
)

type Agent struct {
	ThreadReader     thread.Reader
	ThreadEditor     edit.Writer
	ThreadRelocator  relocation.Relocator
	Runs             run.Run
	Attachments      attachment.Attachment
	Runners          runner.Runner
	Providers        providers.Provider
	Descriptors      installation.Descriptors
	Feed             feed.Feed
	ChatReader       feed.ChatReader
	Recover          recovery.Recover
	DueMoves         due.Moves
	ExtensionThreads extension.Threads
	Engagement       engagement.Removal
	Background       background.Chats
	Importer         importer.Importer
	ToolLimits       limit.ToolLimits
	Lifecycle        interface {
		WarmCatalog(ctx context.Context)
		Shutdown(ctx context.Context) error
	}
}

func New(
	ctx context.Context,
	ports Ports,
) (
	agent *Agent,
	err error,
) {
	parked := due.NewParkedReports(ports.ParkedOperations)
	records, err := store.New(ctx, ports.DB, ports.Events, ports.Snapshots, ports.Emitter, parked.Parked, ports.ThreadFolders)
	if err != nil {
		return nil, fmt.Errorf("agent: new: %w", err)
	}
	stage, err := graph.Build(ctx, ports, records)
	if err != nil {
		return nil, fmt.Errorf("agent: new: %w", err)
	}
	records.Subscribe(stage.Snapshot.Changes.Changed)
	records.Subscribe(relay.NewThreadRelease(
		ports.LedgerSweep,
		ports.LedgerReader,
		ports.LedgerOwners,
		ports.LedgerRefs,
		ports.BlobCollector,
		stage.Feeds.Telemetry.Forget,
		stage.Ingest.Committing.ForgetChat,
		stage.Spawn.Injector,
		func(threadID string) string { return paths.ThreadDir(ports.Home, threadID) },
	))
	waiting, stop := context.WithCancel(context.WithoutCancel(ctx))
	stage.Termwait.Run(waiting)
	ports.LedgerFeed.Subscribe(recovery.NewLedgerSubscriber(
		stage.Snapshot.Changes,
		stage.Feeds.Publishing,
		stage.Unviewed,
		stage.Moves.Watch,
		stage.Live.Running,
		stage.Handed,
		ports.LedgerReader,
		stage.Live.Background,
		ports.Emitter,
		ports.DB,
	))
	ports.LedgerFeed.Subscribe(relay.NewLedgerWatch(stage.Watch.Changed))
	records.Subscribe(func(
		_ context.Context,
		change record.Change,
	) {
		stage.Watch.Changed(change.ThreadID)
	})
	built := newServices(ports, stage, parked)
	built.Lifecycle = &lifecycle{stage: stage, providers: built.Providers, warmStop: func() {}, stop: stop}
	return built, nil
}
