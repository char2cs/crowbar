package manifest

const (
	sizeSmall  = "small"
	sizeMedium = "medium"
	sizeLarge  = "large"
	sizeFull   = "full"
)

func validateModals(parsed Manifest) error {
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
	return requireEntry(parsed, member(keyContrib, "settings-page"), contributes.SettingsPage)
}

func validateModalList(
	parsed Manifest,
	modals []Modal,
) error {
	key := member(keyContrib, "modals")
	for index, modal := range modals {
		if err := validateModal(parsed, element(key, index), modal); err != nil {
			return err
		}
	}
	return rejectDuplicate(key, modalIDs(modals))
}

func validateModal(
	parsed Manifest,
	key string,
	modal Modal,
) error {
	err := requireFields(
		required{key: member(key, "id"), value: modal.ID},
		required{key: member(key, "title"), value: modal.Title},
	)
	if err != nil {
		return err
	}
	if err = requireOneOf(member(key, "size"), modal.Size, sizeSmall, sizeMedium, sizeLarge, sizeFull); err != nil {
		return err
	}
	if err = validateNames(member(key, "params"), modal.Params, forFolder, forThread, whenSpace); err != nil {
		return err
	}
	return requireEntry(parsed, member(key, "entry"), modal.Entry)
}

func validateRenderers(
	parsed Manifest,
	renderers []BlockRenderer,
) error {
	key := member(keyContrib, "block-renderers")
	languages := make([]string, 0, len(renderers))
	for index, renderer := range renderers {
		if err := validateRenderer(parsed, element(key, index), renderer); err != nil {
			return err
		}
		languages = append(languages, renderer.Lang)
	}
	return rejectDuplicate(key, languages)
}

func validateRenderer(
	parsed Manifest,
	key string,
	renderer BlockRenderer,
) error {
	if err := requireFields(required{key: member(key, "lang"), value: renderer.Lang}); err != nil {
		return err
	}
	return requireEntry(parsed, member(key, "entry"), renderer.Entry)
}
