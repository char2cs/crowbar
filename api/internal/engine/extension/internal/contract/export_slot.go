package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	exportSlot       = "slot"
	slotNeedsContext = "slot needs at least one context"
)

func (e *Exports) Slot(
	ctx context.Context,
	surface string,
	builts []model.Context,
) (
	items [][]wittypes.SlotItem,
	err error,
) {
	if len(builts) == 0 {
		return nil, fault.Invalid{Reason: slotNeedsContext}
	}
	wired := make([]wittypes.Context, 0, len(builts))
	for _, built := range builts {
		one, wireErr := wire.WireContext(built)
		if wireErr != nil {
			return nil, wireErr
		}
		wired = append(wired, one)
	}
	bounded, cancel := bound.Within(ctx, builts[0])
	defer cancel()
	results, err := e.instance.Call(bound.Bind(bounded, builts[0]), exportSlot, surface, wired)
	if err != nil {
		return nil, err
	}
	return first[[][]wittypes.SlotItem](results)
}
