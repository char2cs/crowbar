package modal

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
)

const (
	sizeSmall  = "small"
	sizeMedium = "medium"
	sizeLarge  = "large"
	sizeFull   = "full"

	paramFolder  = "folder"
	paramThread  = "thread"
	paramSpace   = "space"
	paramWorking = "working"
)

func Check(modals []Declaration) error {
	key := check.Member(check.KeyContrib, "modals")
	ids := make([]string, 0, len(modals))
	for index, modal := range modals {
		if err := checkModal(check.Element(key, index), modal); err != nil {
			return err
		}
		ids = append(ids, modal.ID)
	}
	return check.Duplicate(key, ids)
}

func checkModal(
	key string,
	modal Declaration,
) error {
	err := check.Fields(
		check.Field{Key: check.Member(key, "id"), Value: modal.ID},
		check.Field{Key: check.Member(key, "title"), Value: modal.Title},
		check.Field{Key: check.Member(key, "entry"), Value: modal.Entry},
	)
	if err != nil {
		return err
	}
	if err = check.OneOf(check.Member(key, "size"), modal.Size, sizeSmall, sizeMedium, sizeLarge, sizeFull); err != nil {
		return err
	}
	return check.Names(check.Member(key, "params"), slices.Clone(modal.Params), paramFolder, paramThread, paramSpace, paramWorking)
}
