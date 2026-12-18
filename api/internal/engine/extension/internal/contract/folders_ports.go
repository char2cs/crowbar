package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
)

type FoldersPorts struct {
	Lister      folder.FolderLister
	Writer      folder.FolderWriter
	Ignore      folder.IgnoreSetter
	Icons       folder.IconStore
	Allocator   folder.PathAllocator
	Threads     thread.ThreadReader
	Mover       thread.ThreadMover
	Spaces      space.SpaceReader
	Paths       FoldersPaths
	Allocations FoldersAllocations
	Grants      FoldersGrants
	Call        FoldersCall
	Creations   FoldersCreations
}
