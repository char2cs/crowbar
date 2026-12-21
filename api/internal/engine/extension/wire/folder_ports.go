package wire

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

type FolderPorts struct {
	Lister      folder.Lister
	Writer      folder.Writer
	Ignore      folder.IgnoreSetter
	Icons       folder.IconStore
	Allocator   folder.PathAllocator
	Allocations folderport.FoldersAllocations
	Allocated   processgate.ProcessAllocations
}
