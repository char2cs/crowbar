package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/scope"
)

func NewDeps(ports Ports) tool.Deps {
	return tool.Deps{
		BranchOut: ports.Branch,
		Rename:    ports.Branch,
		Reader:    thread.reader{Reviews: ports.Reviews},
		Writer:    thread.writer{Comments: ports.Comments},
		Scopes:    scope.Adapter{Diff: ports.Diff, Refs: ports.Refs},
		Pending:   ports.Pending,
	}
}
