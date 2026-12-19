package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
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
	id domain.ExtensionID,
	surface string,
	call domain.SlotCall,
) (
	[]wittypes.SlotItem,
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
