package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	domainagent "github.com/char2cs/crowbar/api/internal/app/repository/folder/agent"
)

func openHub(
	ctx context.Context,
	_ env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	agents := in.agent
	threads := in.app.Usecases.Threads
	in.hub, err = stream.NewHub(ctx, stream.Config{
		Bus:              in.bus,
		Runs:             agents.Runs(),
		Tree:             in.app.Usecases.Folders.Reader,
		ExtensionThreads: agents.ExtensionThreads(),
		OperationLister:  in.app.Usecases.OperationReader,
		OperationReader:  in.repos.OperationReader,
		SpaceLister:      in.repos.SpaceReader,
		FileRoots:        domainagent.NewRoots(in.repos.SpaceReader),
		DocumentAdmitter: in.app.Access.DocumentAdmitter,
		Diagnostics:      in.bench.LSP,
		Threads:          threads,
	})
	if err != nil {
		return layers{}, nil, err
	}
	return in, nil, nil
}
