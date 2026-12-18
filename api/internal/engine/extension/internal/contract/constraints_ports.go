package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

type ConstraintsPorts struct {
	Store   ConstraintsStore
	Folders folder.FolderLister
	Cover   ConstraintsCover
}
