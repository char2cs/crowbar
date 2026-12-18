package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/thread"
)

func NewDeps(ports Ports) tool.Deps {
	return tool.Deps{
		BranchOut: ports.Branch,
		Rename:    ports.Branch,
		Reader:    thread.ThreadReader{Reviews: ports.Reviews},
		Writer:    thread.ThreadWriter{Comments: ports.Comments},
		Scopes:    scope.Scopes{Diff: ports.Diff, Refs: ports.Refs},
		Pending:   ports.Pending,
	}
}
