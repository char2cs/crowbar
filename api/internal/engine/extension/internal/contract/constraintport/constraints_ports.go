package constraintport

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

type ConstraintsPorts struct {
	Store    ConstraintsStore
	Folders  folder.Lister
	Cover    ConstraintsCover
	Declared ConstraintsDeclared
}
