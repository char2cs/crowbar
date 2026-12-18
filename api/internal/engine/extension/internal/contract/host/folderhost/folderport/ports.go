package folderport

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Ports struct {
	Lister      port.FolderLister
	Writer      port.FolderWriter
	Ignore      port.IgnoreSetter
	Icons       port.IconStore
	Allocator   port.PathAllocator
	Threads     port.ThreadReader
	Mover       port.ThreadMover
	Spaces      port.SpaceReader
	Paths       ownership.Paths
	Allocations Allocations
	Grants      Grants
	Call        Call
	Creations   Creations
}
