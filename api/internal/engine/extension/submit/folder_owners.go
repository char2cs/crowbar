package submit

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry"

type FolderOwners interface {
	FolderOwners() []registry.FolderOwner
}
