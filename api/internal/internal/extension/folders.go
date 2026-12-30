package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func extensionFolders(
	in stack.Layers,
) wire.FolderPorts {
	roles := in.Repos.Folder.Extension
	return wire.FolderPorts{
		Lister:  roles.Folders,
		Writer:  roles.Folders,
		Options: roles.Options,
		Subtree: structure.NewSubtreeRemover(
			in.Repos.Folder, in.Agent.Engagement, in.Agent.ThreadEditor, in.Repos.Space.Reader),
		Ignore:      roles.Ignore,
		Icons:       roles.Icons,
		Allocator:   roles.Paths,
		Allocations: roles.Paths,
		Allocated:   roles.Allocations,
	}
}
