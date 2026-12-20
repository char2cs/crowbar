package extension

import (
	folderextension "github.com/char2cs/crowbar/api/internal/app/repository/folder/extension"
	engineextension "github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func extensionFolders(
	in stack.Layers,
) engineextension.FolderPorts {
	repo := in.Repos.Folder
	folders := folderextension.NewFolders(repo)
	paths := folderextension.NewPaths(repo)
	return engineextension.FolderPorts{
		Lister:      folders,
		Writer:      folders,
		Ignore:      folderextension.NewIgnore(repo),
		Icons:       folderextension.NewIcons(repo),
		Allocator:   paths,
		Allocations: paths,
		Allocated:   folderextension.NewAllocations(repo),
	}
}
