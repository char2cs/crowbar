package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	port "github.com/char2cs/crowbar/extensions/git/internal/tool/port"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/thread"
)

type Ports struct {
	Reviews  thread.Reviews
	History  thread.Reviews
	Comments thread.Comments
	Diff     scope.Diff
	Refs     arg.Refs
	Pending  port.Pending
	Branch   Branch
	Folders  scope.Folders
}
