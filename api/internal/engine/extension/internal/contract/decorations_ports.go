package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

type DecorationsPorts struct {
	Store   DecorationsStore
	Folders folder.Lister
	Cover   ConstraintsCover
	Panels  DecorationsPanels
}
