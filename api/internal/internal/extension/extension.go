package extension

import (
	"context"
	"fmt"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	engineextension "github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func Open(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	ports, storage, err := extensionPorts(e, in)
	if err != nil {
		return stack.Layers{}, nil, err
	}
	in.Storage = storage
	in.Stores = ports.Stores
	in.Extension = engineextension.New(ctx, ports)
	running := in.Extension
	bindExtensionCrash(e.Config.CrashBind, running)
	return in, running.Process.Shutdown, nil
}

func bindExtensionCrash(
	bind func(run func(ctx context.Context, id string) error),
	running engineextension.Extension,
) {
	if bind == nil {
		return
	}
	bind(func(
		ctx context.Context,
		id string,
	) error {
		parsed, err := domainextension.NewID(id)
		if err != nil {
			return fmt.Errorf("crash extension: %w", err)
		}
		return running.Tool.Crash(ctx, parsed)
	})
}
