package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/thread"
)

type Ports struct {
	Reviews  thread.Reviews
	Comments thread.Comments
	Diff     scope.Diff
	Refs     diff.Refs
	Pending  tool.Pending
	Branch   Branch
}
