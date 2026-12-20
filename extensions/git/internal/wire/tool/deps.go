package tool

import (
	port "github.com/char2cs/crowbar/extensions/git/internal/tool/port"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/scope"
)

func NewDeps(ports Ports) port.Deps {
	return port.Deps{
		BranchOut: ports.Branch,
		Rename:    ports.Branch,
		Reader:    thread.reader{Reviews: ports.Reviews},
		Writer:    thread.writer{Comments: ports.Comments},
		Scopes:    scope.Adapter{Diff: ports.Diff, Refs: ports.Refs},
		Pending:   ports.Pending,
	}
}
