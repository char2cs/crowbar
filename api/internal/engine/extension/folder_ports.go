package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

type FolderPorts struct {
	Lister      folder.Lister
	Writer      folder.Writer
	Ignore      folder.IgnoreSetter
	Icons       folder.IconStore
	Allocator   folder.PathAllocator
	Allocations contract.FoldersAllocations
	Allocated   contract.ProcessAllocations
}
