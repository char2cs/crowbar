package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type runtimeFactory func(
	ctx context.Context,
	d *descriptor.Descriptor,
) (
	descriptor.Runtime,
	error,
)

func NewRuntimeFactory() descriptor.RuntimeFactory {
	return runtimeFactory(conformRuntime)
}

func (f runtimeFactory) Runtime(
	ctx context.Context,
	d *descriptor.Descriptor,
) (
	descriptor.Runtime,
	error,
) {
	return f(ctx, d)
}

func conformRuntime(
	_ context.Context,
	d *descriptor.Descriptor,
) (
	runtime descriptor.Runtime,
	err error,
) {
	return descriptor.Runtime{
		Spawner:  conformSpawner{descriptor: d},
		Screens:  terminalScreens{descriptor: d},
		Hooks:    newConformHooks(d),
		Resumes:  conformResumes{descriptor: d},
		Argv:     conformArgv{descriptor: d},
		Serving:  conformServing{descriptor: d},
		Versions: conformVersions{descriptor: d},
	}, nil
}
