package submit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/slot"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const modeParam = "mode"

type slotCaller struct {
	host Host
}

func NewSlotCaller(
	host Host,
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
	return &slotCaller{host: host}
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
	built, err := c.host.CallIn(ctx, call.Space)
	if err != nil {
		return nil, err
	}
	built.FolderID = call.Folder
	built.FolderKey = model.FolderKey(call.OwnerKey)
	built.Params = []model.Param{{Name: modeParam, Value: string(call.Mode)}}
	items, err := c.host.Slot(ctx, id, surface, []contract.ContextCall{built})
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return items[0], nil
}
