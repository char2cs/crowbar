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
	removals := reconcile.NewStoredRemovals(repos.Operation.Intents, repos.Operation.Intents, repos.Operation.Settler, repos.Folder, threads, space,
		repos.Operation.Starter, repos.Operation.Intents)
	leases := reconcile.NewBootLeases(in.Broker.Sweeper, repos.Operation.Lease)
	moves := reconcile.NewBootMoves(agents.Recover(), repos.Space.Reader, repos.Folder, threads)
	placements := reconcile.NewBootPlacements(repos.Space.Reader, repos.Folder, threads, repos.Operation.Reader, repos.Folder, repos.Folder, threads)
	operations := reconcile.NewBootOperations(repos.Operation.Intents, repos.Operation.Reader, repos.Operation.Intents, repos.Operation.Settler, threads, threads,
		repos.Folder, registry.NewBootOwners(in.Registry), removals, agents.Recover())
	return reconcileFlows{
		watch: reconcile.New(events, repos.Space.Reader, repos.Operation.Reader, repos.Folder, threads, repos.Folder, in.Files,
			repos.Operation.Pending, repos.Operation.Settler, host.Target, in.Engines.Workbench.Terminal, repos.Folder, threads),
		boot:     reconcile.NewBoot(leases, moves, placements, operations, view.Boot(host.Process.Boot), events.Drain),
		retry:    reconcile.NewRetry(repos.Folder, repos.Operation.Reader, repos.Operation.Intents, repos.Operation.Settler, folderRetry),
		removals: removals,
	}
}
