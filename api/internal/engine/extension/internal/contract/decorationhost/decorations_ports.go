package decorationhost

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

type DecorationsPorts struct {
	Store   DecorationsStore
	Folders folder.Lister
	Cover   constrainthost.ConstraintsCover
	Panels  DecorationsPanels
}
