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
	Hub                  = hub.Hub
	Handler              = handler.Handler
	HandlerHub           = dispatch.HandlerHub
	DispatchSession      = dispatch.DispatchSession
	Connection           = conn.Connection
	Keepalive            = keepalive.Keepalive
	SourceDocAdmitter    = doc.SourceDocAdmitter
	SourceLspDiagnostics = lsp.SourceLspDiagnostics
)

type Bus interface {
	emitter.PresenceEmitter
	join.HubBus
	spaces.SourceSpacesHead
	operation.SourceOperationsHead
}

type Config struct {
	Bus              Bus
	Runs             viewer.ViewersRuns
	Tree             space.SourceSpaceTree
	ExtensionThreads space.SourceSpaceThreads
	OperationLister  operation.SourceOperationsLister
	OperationReader  operation.SourceOperationsReader
	SpaceLister      spaces.SourceSpacesLister
	FileRoots        files.SourceFilesRoots
	DocumentAdmitter doc.SourceDocAdmitter
	Diagnostics      lsp.SourceLspDiagnostics
	Threads          usecase.Usecase
}

func NewHub(
	ctx context.Context,
	cfg Config,
) (
	*Hub,
	error,
) {
	sessions := hub.NewSessions()
	holder := refcount.NewRefcount(map[scope.ScopeKind][]refcount.RefcountResource{
		scope.ScopeChat: {viewer.NewViewers(cfg.Runs, cfg.Bus)},
	})
	members := presence.NewPresence(holder, cfg.Bus, sessions)
	tree := space.NewSourceSpace(cfg.Tree, cfg.ExtensionThreads)
	operations := operation.NewSourceOperations(cfg.OperationLister, cfg.Bus)
	listed := spaces.NewSourceSpaces(cfg.SpaceLister, cfg.Bus)
	gates := map[scope.ScopeKind]scope.ScopeGate{
		scope.ScopeFiles: files.NewSourceFiles(cfg.FileRoots),
		scope.ScopeDoc:   doc.NewSourceDoc(cfg.DocumentAdmitter),
	}
	reads := map[scope.ScopeKind]read.ReadReader{
		scope.ScopeSpaces:     listed,
		scope.ScopeSpace:      tree,
		scope.ScopeOperations: operations,
		scope.ScopeLsp:        lsp.NewSourceLsp(cfg.Diagnostics),
	}
	deltas := map[scope.ScopeKind]join.HubDeltas{
		scope.ScopeSpace:      space.NewSpaceDeltas(tree, cfg.Tree),
		scope.ScopeOperations: operation.NewOperationDeltas(operations, cfg.OperationReader),
	}
	return hub.NewHub(ctx, cfg.Bus, cfg.Bus, filter.NewScopeAdmission(gates), members, sessions, reads, deltas,
		streamthread.NewSourceThread(cfg.Threads.Feeds, cfg.Threads.Artifacts, cfg.Threads.Reads))
}

func NewHandler(
	hub HandlerHub,
) *Handler {
	return handler.NewHandler(hub, keepalive.DefaultKeepalive())
}
