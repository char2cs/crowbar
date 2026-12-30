package folderport

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
)

type FoldersPorts struct {
	Lister      folder.Lister
	Writer      folder.Writer
	Options     folder.OptionsSetter
	Subtree     folder.SubtreeRemover
	Ignore      folder.IgnoreSetter
	Icons       folder.IconStore
	Allocator   folder.PathAllocator
	Threads     thread.Reader
	Mover       thread.Mover
	Spaces      space.Reader
	Paths       FoldersPaths
	Allocations FoldersAllocations
	CrowbarHome string
	Cover       constraintport.ConstraintsCover
	Call        FoldersCall
	Creations   FoldersCreations
}
