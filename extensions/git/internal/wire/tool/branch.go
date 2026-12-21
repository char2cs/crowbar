package tool

import (
	port "github.com/char2cs/crowbar/extensions/git/internal/tool/port"
)

type Branch interface {
	port.BranchOuter
	port.BranchRenamer
}
