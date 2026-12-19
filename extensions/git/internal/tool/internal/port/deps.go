package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
)

type Deps struct {
	BranchOut BranchOuter
	Rename    BranchRenamer
	Reader    ThreadReader
	Writer    ThreadWriter
	Scopes    filescope.Scopes
	Pending   Pending
}
