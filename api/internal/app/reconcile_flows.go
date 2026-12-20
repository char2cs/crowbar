package app

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
)

type reconcileFlows struct {
	watch    *reconcile.Reconcile
	boot     *reconcile.Boot
	retry    *reconcile.Retry
	removals *reconcile.StoredRemovals
}

func newReconcile(
	in Inputs,
	space *structure.Space,
	folderRetry *structure.FolderRetry,
) reconcileFlows {
	repos := in.Repositories
	agents := in.Engines.Agents
	threads := agents.Threads()
	host := in.Engines.Extensions
	events := in.Engines.Bus
	removals := reconcile.NewStoredRemovals(repos.Intents, repos.Intents, repos.OperationSettle, repos.Folder, threads, space,
		repos.OperationStart, repos.Intents)
	leases := reconcile.NewBootLeases(in.Broker.Sweeper, repos.Lease)
	moves := reconcile.NewBootMoves(agents.Recover(), repos.SpaceReader, repos.Folder, threads)
	placements := reconcile.NewBootPlacements(repos.SpaceReader, repos.Folder, threads, repos.OperationReader, repos.Folder, repos.Folder, threads)
	operations := reconcile.NewBootOperations(repos.Intents, repos.OperationReader, repos.Intents, repos.OperationSettle, threads, threads,
		repos.Folder, registry.NewBootOwners(in.Registry), removals, agents.Recover())
	return reconcileFlows{
		watch: reconcile.New(events, repos.SpaceReader, repos.OperationReader, repos.Folder, threads, repos.Folder, in.Files,
			repos.OperationReader, repos.OperationSettle, host, in.Engines.Workbench.Terminal, repos.Folder, threads),
		boot:     reconcile.NewBoot(leases, moves, placements, operations, view.Boot(host.Boot), events.Drain),
		retry:    reconcile.NewRetry(repos.Folder, repos.OperationReader, repos.Intents, repos.OperationSettle, folderRetry),
		removals: removals,
	}
}
