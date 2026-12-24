package tool

import (
	port "github.com/char2cs/crowbar/extensions/git/internal/tool/port"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/tool/internal/thread"
)

func NewDeps(ports Ports) port.Deps {
	return port.Deps{
		BranchOut: ports.Branch,
		Rename:    ports.Branch,
		Reader:    thread.NewReader(ports.Reviews),
		History:   thread.NewReader(ports.History),
		Writer:    thread.NewWriter(ports.Comments),
		Scopes:    scope.Adapter{Diff: ports.Diff, Refs: ports.Refs, Folders: ports.Folders},
		Pending:   ports.Pending,
	}
}
