package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type DecorationsPorts struct {
	Store   DecorationsStore
	Folders port.FolderLister
	Cover   ConstraintsCover
	Panels  DecorationsPanels
}
