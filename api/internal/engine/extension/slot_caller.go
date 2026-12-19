package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const modeParam = "mode"

type SlotCaller struct {
	extension *Extension
}

func NewSlotCaller(
	extension *Extension,
) *SlotCaller {
	return &SlotCaller{extension: extension}
}

func (c *SlotCaller) Slot(
	ctx context.Context,
	id extension.ID,
	surface string,
	call slot.Call,
) (
	[]runtime.SlotItem,
	error,
) {
	built, err := c.extension.callIn(ctx, call.Space)
	if err != nil {
		return nil, err
	}
	built.FolderID = call.Folder
	built.FolderKey = model.FolderKey(call.OwnerKey)
	built.Params = []model.Param{{Name: modeParam, Value: string(call.Mode)}}
	items, err := c.extension.Slot(ctx, id, surface, []CallContext{built})
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return items[0], nil
}
