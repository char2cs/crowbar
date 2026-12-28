package runtime

import (
	"cmp"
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
	limits guest.Limits,
) (
	built guest.Instance,
	err error,
) {
	account, err := runtime.memory.Admit(cmp.Or(limits.Memory, runtime.config.InstanceMemory))
	if err != nil {
		return nil, fmt.Errorf(admitFailure, err)
	}
	inner, err := instance.New(ctx, runtime.linker, module, imports, account)
	if err != nil {
		account.Close()
		return nil, err
	}
	return guest.New(inner, budget.New(runtime.config.Clock), runtime.config.Limits, limits.CPU, account), nil
}
