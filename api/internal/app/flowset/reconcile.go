package flowset

import (
	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
)

func newReconcile(
	in dependency.Inputs,
	flows structure.Flows,
	threads Newthread,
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
		Stopped:          repos.Operation.Intents,
		LapseOperations:  repos.Operation.Reader,
		LapseFolders:     repos.Folder,
		Threads:          reader,
		ThreadList:       reader,
		Minter:           editor,
		Remover:          editor,
		Relocator:        agents.ThreadRelocator,
		Recovery:         agents.Recover,
		Setup:            threads.Flows.Start,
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
		Runner:           flows.Space,
		Retrier:          flows.Retry,
		RetryThreads:     threads.Reprovision,
		FailedRows:       repos.Folder.Extension.Folders,
		Extensions:       view.Boot(host.Process),
		Removals:         structure.NewSubtreeRemover(repos.Folder, agents.Engagement, editor, repos.Space.Reader).Resume,
		Outbox:           events.Drain,
	})
}
