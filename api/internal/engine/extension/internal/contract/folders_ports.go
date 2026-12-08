package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type FoldersPorts struct {
	Lister      port.FolderLister
	Writer      port.FolderWriter
	Ignore      port.IgnoreSetter
	Icons       port.IconStore
	Allocator   port.PathAllocator
	Threads     port.ThreadReader
	Mover       port.ThreadMover
	Spaces      port.SpaceReader
	Paths       FoldersPaths
	Allocations FoldersAllocations
	Grants      FoldersGrants
	Call        FoldersCall
	Creations   FoldersCreations
}
