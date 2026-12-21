package panel

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	sizeSmall  = "small"
	sizeMedium = "medium"
	sizeLarge  = "large"
	sizeFull   = "full"
)

func CheckModals(parsed document.Manifest) error {
	contributes := parsed.Contributes
	if err := validateModalList(parsed, contributes.Modals); err != nil {
		return err
	}
	if err := validateRenderers(parsed, contributes.BlockRenderers); err != nil {
		return err
	}
	if contributes.SettingsPage == "" {
		return nil
	}
	return check.RequireEntry(parsed, refuse.Member(refuse.KeyContrib, "settings-page"), contributes.SettingsPage)
}

func validateModalList(
	parsed document.Manifest,
	modals []document.Modal,
) error {
	key := refuse.Member(refuse.KeyContrib, "modals")
	for index, modal := range modals {
		if err := validateModal(parsed, refuse.Element(key, index), modal); err != nil {
			return err
		}
	}
	return refuse.Duplicate(key, action.ModalIDs(modals))
}

func validateModal(
	parsed document.Manifest,
	key string,
	modal document.Modal,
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
	if err = refuse.Names(refuse.Member(key, "params"), modal.Params, forFolder, forThread, action.WhenSpace); err != nil {
		return err
	}
	return check.RequireEntry(parsed, refuse.Member(key, "entry"), modal.Entry)
}

func validateRenderers(
	parsed document.Manifest,
	renderers []document.BlockRenderer,
) error {
	key := refuse.Member(refuse.KeyContrib, "block-renderers")
	languages := make([]string, 0, len(renderers))
	for index, renderer := range renderers {
		if err := validateRenderer(parsed, refuse.Element(key, index), renderer); err != nil {
			return err
		}
		languages = append(languages, renderer.Lang)
	}
	return refuse.Duplicate(key, languages)
}

func validateRenderer(
	parsed document.Manifest,
	key string,
	renderer document.BlockRenderer,
) error {
	if err := refuse.Fields(refuse.Required{Key: refuse.Member(key, "lang"), Value: renderer.Lang}); err != nil {
		return err
	}
	return check.RequireEntry(parsed, refuse.Member(key, "entry"), renderer.Entry)
}
