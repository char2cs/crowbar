package runtime

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const admitFailure = "runtime: admit instance: %w"

func (runtime *Engine) Instantiate(
	ctx context.Context,
	module loader.Module,
	imports wit.Imports,
) (
	built guest.Instance,
	err error,
) {
	account, err := runtime.memory.Admit(runtime.config.InstanceMemory)
	if err != nil {
		return nil, fmt.Errorf(admitFailure, err)
	}
	metered := budget.New(runtime.config.Clock)
	inner, err := instance.New(ctx, runtime.linker, module, metered.Wrap(imports), account)
	if err != nil {
		account.Close()
		return nil, err
	}
	return guest.New(inner, metered, runtime.config.Limits, account), nil
}
