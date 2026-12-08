package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type ConstraintsPorts struct {
	Store   ConstraintsStore
	Folders port.FolderLister
	Cover   ConstraintsCover
}
