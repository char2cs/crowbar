package ownership

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

type CoverPorts struct {
	Paths       folderport.FoldersPaths
	Allocations folderport.FoldersAllocations
	Grants      CoverGrants
	Spaces      portspace.Reader
	Home        string
	CrowbarHome string
}
