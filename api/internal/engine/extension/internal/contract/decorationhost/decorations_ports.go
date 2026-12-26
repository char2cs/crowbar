package decorationhost

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
)

type DecorationsPorts struct {
	Store    DecorationsStore
	Folders  folder.Lister
	Cover    constraintport.ConstraintsCover
	Declared DecorationsDeclared
	Threads  thread.Reader
}
