package tool

import "github.com/char2cs/crowbar/extensions/git/internal/tool"

func NewDeps(ports Ports) tool.Deps {
	return tool.Deps{
		BranchOut: ports.Branch,
		Rename:    ports.Branch,
		Reader:    threadReader{reviews: ports.Reviews},
		Writer:    threadWriter{comments: ports.Comments},
		Scopes:    scopes{diff: ports.Diff, refs: ports.Refs},
		Pending:   ports.Pending,
	}
}
