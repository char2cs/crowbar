package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/hub"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/viewer"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/filter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/doc"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/location"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/lsp"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/operation"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/roster"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/space"
	streamthread "github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/thread"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/keepalive"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/upgrade"
	"github.com/char2cs/crowbar/api/internal/domain/document"
)

type Hub = hub.Hub

func NewHub(
	ctx context.Context,
	cfg Config,
) (
	Hub,
	error,
) {
	sessions := hub.NewSessions()
	locator := location.NewResolver(cfg.ThreadDirs, cfg.SpaceRoots)
	holder := refcount.New(map[subscription.Kind][]refcount.Resource{
		subscription.Chat:  {viewer.New(cfg.Runs, cfg.Bus)},
		subscription.Files: {file.NewWatches(locator, cfg.ThreadFiles, cfg.SpaceFiles)},
		subscription.Doc:   {doc.NewWatches(cfg.DocumentWatcher)},
		subscription.Lsp:   {lsp.NewReleases(locator, cfg.Diagnostics)},
	})
	members := presence.New(holder, cfg.Bus, sessions)
	tree := space.NewSource(cfg.Tree, cfg.ExtensionThreads)
	operations := operation.NewSource(cfg.OperationLister, cfg.Bus)
	listed := roster.NewSource(cfg.SpaceLister, cfg.Bus)
	files := file.New(locator)
	documents := doc.New(cfg.DocumentAdmitter)
	gates := map[subscription.Kind]subscription.Gate{
		subscription.Files: files,
		subscription.Doc:   documents,
	}
	reads := map[subscription.Kind]topic.Source{
		subscription.Spaces:     listed,
		subscription.Space:      tree,
		subscription.Operations: operations,
		subscription.Lsp:        lsp.New(locator, cfg.Diagnostics),
		subscription.Files:      files,
		subscription.Doc:        documents,
	}
	deltas := map[subscription.Kind]join.Deltas{
		subscription.Spaces:     roster.NewDeltas(listed),
		subscription.Space:      space.NewDeltas(tree, cfg.Tree),
		subscription.Operations: operation.NewDeltas(operations, cfg.OperationReader),
		subscription.Files:      file.NewDeltas(document.AuthorityWorkspace),
		subscription.Doc:        file.NewDeltas(document.AuthorityHost),
		subscription.Lsp:        lsp.NewDeltas(locator, cfg.Diagnostics),
	}
	return hub.New(ctx, cfg.Bus, cfg.Bus, filter.NewAdmission(gates), members, sessions, reads, deltas,
		streamthread.NewSource(cfg.Threads.Feeds, cfg.Threads.Artifacts, cfg.Threads.Reads))
}

func NewHandler(
	streams HandlerHub,
) *Handler {
	return upgrade.New(streams, keepalive.Default())
}
