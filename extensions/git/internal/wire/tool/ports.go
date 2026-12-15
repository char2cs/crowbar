package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

type Ports struct {
	Reviews  Reviews
	Comments Comments
	Diff     Diff
	Refs     diff.Refs
	Pending  tool.Pending
	Branch   Branch
}
