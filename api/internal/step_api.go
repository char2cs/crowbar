package internal

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func (b *builder) openAPI(
	ctx context.Context,
	staticFS fs.FS,
) (
	err error,
) {
	hub, err := b.openHub(ctx)
	if err != nil {
		return err
	}
	idempotency, err := adapterstore.NewIdempotencyStore(b.adapters.Store(adapter.Client), b.clock)
	if err != nil {
		return fmt.Errorf("idempotency: %w", err)
	}
	b.api = crowbarapi.New(apiUseCases(b.app.Usecases), apiAccess(b.app.Access), hub, crowbarapi.Options{
		Exposure:           b.exposure,
		Catalogue:          extension.NewCatalogueSource(b.extension),
		DeadLetters:        b.bus,
		Idempotency:        idempotency,
		Logs:               b.cfg.logs,
		Perf:               b.perf,
		StaticFS:           staticFS,
		PreAuthReadTimeout: preAuthReadTimeout,
		Home:               b.home.Root(),
		Now:                b.clock.Now,
	})
	return nil
}

func (b *builder) openHub(
	ctx context.Context,
) (
	*stream.Hub,
	error,
) {
	sessions := stream.NewSessions()
	agents := b.agent
	holder := stream.NewRefcount(map[stream.ScopeKind][]stream.RefcountResource{
		stream.ScopeChat: {stream.NewViewers(agents.Runs(), b.bus)},
	})
	presence := stream.NewPresence(holder, b.bus, sessions)
	tree := b.app.Usecases.Folders.Reader
	space := stream.NewSourceSpace(tree)
	operations := stream.NewSourceOperations(b.app.Usecases.OperationReader, b.bus)
	spaces := stream.NewSourceSpaces(b.repos.SpaceReader, b.bus)
	threads := b.app.Usecases.Threads
	gates := map[stream.ScopeKind]stream.ScopeGate{
		stream.ScopeFiles: stream.NewSourceFiles(folder.NewPlacementFolders(b.repos.SpaceReader)),
		stream.ScopeDoc:   stream.NewSourceDoc(b.app.Access.DocumentAdmitter),
	}
	reads := map[stream.ScopeKind]stream.ReadReader{
		stream.ScopeSpaces:     spaces,
		stream.ScopeSpace:      space,
		stream.ScopeOperations: operations,
		stream.ScopeLsp:        stream.NewSourceLsp(b.bench.LSP),
	}
	deltas := map[stream.ScopeKind]stream.HubDeltas{
		stream.ScopeSpace:      stream.NewSpaceDeltas(space, tree),
		stream.ScopeOperations: stream.NewOperationDeltas(operations, b.repos.OperationReader),
	}
	return stream.NewHub(ctx, b.bus, b.bus, stream.NewScopeAdmission(gates), presence, sessions, reads, deltas,
		stream.NewSourceThread(threads.Feeds, threads.Artifacts))
}
