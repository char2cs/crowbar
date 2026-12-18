package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

type Ports struct {
	Reviews  Reviews
	Comments Comments
	Diff     Diff
	Refs     arg.Refs
	Pending  tool.Pending
	Branch   Branch
}
