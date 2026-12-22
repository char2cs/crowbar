package footer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

const modeParam = "mode"

type slotCaller struct {
	calls submit.Calls
	slots Slots
}

func NewSlotCaller(
	calls submit.Calls,
	slots Slots,
) interface {
	Slot(
		ctx context.Context,
		id extension.ID,
		surface string,
		call slot.Call,
	) (
		[]wittypes.SlotItem,
		error,
	)
} {
	return &slotCaller{calls: calls, slots: slots}
}

func (c *slotCaller) Slot(
	ctx context.Context,
	id extension.ID,
	surface string,
	call slot.Call,
) (
	[]wittypes.SlotItem,
	error,
) {
	built, err := c.calls.CallIn(ctx, call.Space)
	if err != nil {
		return nil, err
	}
	built.FolderID = call.Folder
	built.FolderKey = model.FolderKey(call.OwnerKey)
	built.Params = []model.Param{{Name: modeParam, Value: string(call.Mode)}}
	items, err := c.slots.Slot(ctx, id, surface, []scope.ContextCall{built})
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return items[0], nil
}
