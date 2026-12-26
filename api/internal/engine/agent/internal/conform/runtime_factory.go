package conform

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/conform/internal/serve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"
)

type runtimeFactory func(
	ctx context.Context,
	d *descriptor.Descriptor,
) (
	descriptor.Runtime,
	error,
)

func NewRuntimeFactory() descriptor.RuntimeFactory {
	return runtimeFactory(build)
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

func build(
	_ context.Context,
	d *descriptor.Descriptor,
) (
	runtime descriptor.Runtime,
	err error,
) {
	return descriptor.Runtime{
		Spawner:  spawner{descriptor: d},
		Screens:  screen.NewTerminalScreens(d),
		Hooks:    newHooks(d),
		Resumes:  serve.NewResumes(d),
		Argv:     serve.NewArgv(d),
		Serving:  serve.NewServing(d),
		Versions: serve.NewVersions(d),
	}, nil
}
