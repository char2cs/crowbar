//go:build tinygo

package importset

import (
	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

func folderImports() folder.Imports {
	return folder.Imports{
		Upsert:            witfolders.Upsert,
		Remove:            witfolders.Remove,
		List:              witfolders.List,
		AllocatePath:      witfolders.AllocatePath,
		PutIcon:           witfolders.PutIcon,
		SetIgnorePatterns: witfolders.SetIgnorePatterns,
	}
}
