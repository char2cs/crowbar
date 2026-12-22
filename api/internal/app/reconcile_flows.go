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
	reader, editor, relocator := agents.ThreadReader, agents.ThreadEditor, agents.ThreadRelocator
	host := in.Engines.Extensions
	events := in.Engines.Bus
	removals := reconcile.NewStoredRemovals(repos.Operation.Intents, repos.Operation.Intents, repos.Operation.Settler, repos.Folder, reader, editor, space,
		repos.Operation.Starter, repos.Operation.Intents)
	leases := reconcile.NewBootLeases(in.Broker.Sweeper, repos.Operation.Lease)
	moves := reconcile.NewBootMoves(agents.Recover, repos.Space.Reader, repos.Folder, relocator, reader)
	placements := reconcile.NewBootPlacements(repos.Space.Reader, repos.Folder, reader, repos.Operation.Reader, repos.Folder, repos.Folder, reader)
	operations := reconcile.NewBootOperations(repos.Operation.Intents, repos.Operation.Reader, repos.Operation.Intents, repos.Operation.Settler, reader, reader, editor,
		repos.Folder, registry.NewBootOwners(in.Registry), removals, agents.Recover)
	return reconcileFlows{
		watch: reconcile.New(events, repos.Space.Reader, repos.Operation.Reader, repos.Folder, reader, editor, repos.Folder, in.Files,
			repos.Operation.Pending, repos.Operation.Settler, host.Target, in.Engines.Workbench.Terminal, repos.Folder, reader),
		boot:     reconcile.NewBoot(leases, moves, placements, operations, view.Boot(host.Process), events.Drain),
		retry:    reconcile.NewRetry(repos.Folder, repos.Operation.Reader, repos.Operation.Intents, repos.Operation.Settler, folderRetry),
		removals: removals,
	}
}
