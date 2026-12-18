package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

type DecorationsPorts struct {
	Store   DecorationsStore
	Folders folder.FolderLister
	Cover   ConstraintsCover
	Panels  DecorationsPanels
}
