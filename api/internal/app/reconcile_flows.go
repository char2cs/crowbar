package app

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
)

func newReconcile(
	in Inputs,
	space *structure.Space,
	folderRetry *structure.FolderRetry,
) reconcile.Flows {
	repos := in.Repositories
	agents := in.Engines.Agents
	reader, editor := agents.ThreadReader, agents.ThreadEditor
	host := in.Engines.Extensions
	events := in.Engines.Bus
	return reconcile.New(reconcile.Deps{
		Bus:              events,
		Spaces:           repos.Space.Reader,
		PathFolders:      repos.Folder,
		Paths:            in.Files,
		LapseOperations:  repos.Operation.Reader,
		LapseFolders:     repos.Folder,
		Threads:          reader,
		ThreadList:       reader,
		Minter:           editor,
		Remover:          editor,
		Relocator:        agents.ThreadRelocator,
		Recovery:         agents.Recover,
		ThreadOperations: repos.Operation.Pending,
		ThreadCancel:     repos.Operation.Settler,
		Decorations:      host.Target,
		Terminals:        in.Engines.Workbench.Terminal,
		Working:          reader,
		Orphans:          in.Broker.Sweeper,
		Leases:           repos.Operation.Lease,
		Operations:       repos.Operation.Reader,
		Locator:          repos.Folder,
		Rows:             repos.Folder,
		Unfinished:       repos.Operation.Intents,
		Attempts:         repos.Operation.Intents,
		Settler:          repos.Operation.Settler,
		Deletions:        reader,
		Owners:           registry.NewBootOwners(in.Registry),
		Starter:          repos.Operation.Starter,
		Intents:          repos.Operation.Intents,
		Runner:           space,
		Retrier:          folderRetry,
		Extensions:       view.Boot(host.Process),
		Outbox:           events.Drain,
	})
}
