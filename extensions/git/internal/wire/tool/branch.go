package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

type Branch interface {
	tool.BranchOuter
	tool.BranchRenamer
}
