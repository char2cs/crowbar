package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type FolderPorts struct {
	Lister      port.FolderLister
	Writer      port.FolderWriter
	Ignore      port.IgnoreSetter
	Icons       port.IconStore
	Allocator   port.PathAllocator
	Allocations contract.FoldersAllocations
	Allocated   contract.ProcessAllocations
}
