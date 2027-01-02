package page

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	sizeSmall  = "small"
	sizeMedium = "medium"
	sizeLarge  = "large"
	sizeFull   = "full"
	forSpace   = "space"
	forWorking = "working"
)

type Modal struct {
	ID     string   `yaml:"id"`
	Title  string   `yaml:"title"`
	Entry  string   `yaml:"entry"`
	Size   string   `yaml:"size"`
	Params []string `yaml:"params"`
}

func CheckModals(
	listing check.Listing,
	modals []Modal,
) error {
	key := refuse.Member(refuse.KeyContrib, "modals")
	for index, modal := range modals {
		if err := validateModal(listing, refuse.Element(key, index), modal); err != nil {
			return err
		}
	}
	return refuse.Duplicate(key, ModalIDs(modals))
}

func validateModal(
	listing check.Listing,
	key string,
	modal Modal,
) error {
	err := refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "id"), Value: modal.ID},
		refuse.Required{Key: refuse.Member(key, "title"), Value: modal.Title},
	)
	if err != nil {
		return err
	}
	if err = refuse.OneOf(refuse.Member(key, "size"), modal.Size, sizeSmall, sizeMedium, sizeLarge, sizeFull); err != nil {
		return err
	}
	if err = refuse.Names(refuse.Member(key, "params"), modal.Params, forFolder, forThread, forSpace, forWorking); err != nil {
		return err
	}
	return check.RequireEntry(listing, refuse.Member(key, "entry"), modal.Entry)
}

func ModalIDs(modals []Modal) (ids []string) {
	ids = make([]string, 0, len(modals))
	for _, modal := range modals {
		ids = append(ids, modal.ID)
	}
	return ids
}
