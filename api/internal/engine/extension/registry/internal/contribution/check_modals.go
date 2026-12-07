package contribution

import (
	"slices"
)

const (
	sizeSmall  = "small"
	sizeMedium = "medium"
	sizeLarge  = "large"
	sizeFull   = "full"
)

func checkModals(set Set) error {
	key := member(keyContrib, "modals")
	ids := make([]string, 0, len(set.Modals))
	for index, modal := range set.Modals {
		if err := checkModal(element(key, index), modal); err != nil {
			return err
		}
		ids = append(ids, modal.ID)
	}
	return rejectDuplicate(key, ids)
}

func checkModal(
	key string,
	modal Modal,
) error {
	err := requireFields(
		field{key: member(key, "id"), value: modal.ID},
		field{key: member(key, "title"), value: modal.Title},
		field{key: member(key, "entry"), value: modal.Entry},
	)
	if err != nil {
		return err
	}
	if err = requireOneOf(member(key, "size"), modal.Size, sizeSmall, sizeMedium, sizeLarge, sizeFull); err != nil {
		return err
	}
	return checkNames(member(key, "params"), slices.Clone(modal.Params), forFolder, forThread, whenSpace)
}
