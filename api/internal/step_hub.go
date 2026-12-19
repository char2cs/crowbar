package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	folderagent "github.com/char2cs/crowbar/api/internal/app/repository/folder/agent"
)

func openHub(
	ctx context.Context,
	_ env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	sessions := stream.NewSessions()
	agents := in.agent
	holder := stream.NewRefcount(map[stream.ScopeKind][]stream.RefcountResource{
		stream.ScopeChat: {stream.NewViewers(agents.Runs(), in.bus)},
	})
	presence := stream.NewPresence(holder, in.bus, sessions)
	tree := in.app.Usecases.Folders.Reader
	space := stream.NewSourceSpace(tree, agents.ExtensionThreads())
	operations := stream.NewSourceOperations(in.app.Usecases.OperationReader, in.bus)
	spaces := stream.NewSourceSpaces(in.repos.SpaceReader, in.bus)
	threads := in.app.Usecases.Threads
	gates := map[stream.ScopeKind]stream.ScopeGate{
		stream.ScopeFiles: stream.NewSourceFiles(folderagent.NewRoots(in.repos.SpaceReader)),
		stream.ScopeDoc:   stream.NewSourceDoc(in.app.Access.DocumentAdmitter),
	}
	reads := map[stream.ScopeKind]stream.ReadReader{
		stream.ScopeSpaces:     spaces,
		stream.ScopeSpace:      space,
		stream.ScopeOperations: operations,
		stream.ScopeLsp:        stream.NewSourceLsp(in.bench.LSP),
	}
	deltas := map[stream.ScopeKind]stream.HubDeltas{
		stream.ScopeSpace:      stream.NewSpaceDeltas(space, tree),
		stream.ScopeOperations: stream.NewOperationDeltas(operations, in.repos.OperationReader),
	}
	in.hub, err = stream.NewHub(ctx, in.bus, in.bus, stream.NewScopeAdmission(gates), presence, sessions, reads, deltas,
		stream.NewSourceThread(threads.Feeds, threads.Artifacts, threads.Reads))
	if err != nil {
		return layers{}, nil, err
	}
	return in, nil, nil
}
