package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/doc"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/emitter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/files"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/filter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/handler"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/hub"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/keepalive"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/lsp"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/operation"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/space"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/spaces"
	streamthread "github.com/char2cs/crowbar/api/internal/api/stream/internal/thread"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/viewer"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type (
	Hub             = hub.Hub
	Handler         = handler.Handler
	HandlerHub      = dispatch.HandlerHub
	DispatchSession = dispatch.Session
	Connection      = conn.Connection
	Keepalive       = keepalive.Keepalive
	DocAdmitter     = doc.Admitter
	LspDiagnostics  = lsp.Diagnostics
)

type Bus interface {
	emitter.Presence
	join.Bus
	spaces.Head
	operation.Head
}

type Config struct {
	Bus              Bus
	Runs             viewer.Runs
	Tree             space.Tree
	ExtensionThreads space.Threads
	OperationLister  operation.Lister
	OperationReader  operation.Reader
	SpaceLister      spaces.Lister
	FileRoots        files.Roots
	DocumentAdmitter doc.Admitter
	Diagnostics      lsp.Diagnostics
	Threads          usecase.Usecase
}

func NewHub(
	ctx context.Context,
	cfg Config,
) (
	Hub,
	error,
) {
	sessions := hub.NewSessions()
	holder := refcount.New(map[scope.Kind][]refcount.Resource{
		scope.Chat: {viewer.New(cfg.Runs, cfg.Bus)},
	})
	members := presence.New(holder, cfg.Bus, sessions)
	tree := space.NewSource(cfg.Tree, cfg.ExtensionThreads)
	operations := operation.NewSource(cfg.OperationLister, cfg.Bus)
	listed := spaces.NewSource(cfg.SpaceLister, cfg.Bus)
	gates := map[scope.Kind]scope.Gate{
		scope.Files: files.New(cfg.FileRoots),
		scope.Doc:   doc.New(cfg.DocumentAdmitter),
	}
	reads := map[scope.Kind]read.Reader{
		scope.Spaces:     listed,
		scope.Space:      tree,
		scope.Operations: operations,
		scope.Lsp:        lsp.New(cfg.Diagnostics),
	}
	deltas := map[scope.Kind]join.Deltas{
		scope.Space:      space.NewDeltas(tree, cfg.Tree),
		scope.Operations: operation.NewDeltas(operations, cfg.OperationReader),
	}
	return hub.New(ctx, cfg.Bus, cfg.Bus, filter.NewAdmission(gates), members, sessions, reads, deltas,
		streamthread.NewSource(cfg.Threads.Feeds, cfg.Threads.Artifacts, cfg.Threads.Reads))
}

func NewHandler(
	hub HandlerHub,
) Handler {
	return handler.New(hub, keepalive.Default())
}
