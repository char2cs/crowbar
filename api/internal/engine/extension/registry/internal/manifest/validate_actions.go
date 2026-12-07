package manifest

import (
	"strings"
)

const (
	surfaceRow        = "row"
	surfaceSpace      = "space"
	surfaceComposer   = "composer"
	placementHover    = "hover"
	placementMenu     = "menu"
	onAlways          = "always"
	onOwned           = "owned"
	onStated          = "stated"
	orderBefore       = "before:"
	reasonOrder       = "must be before:<entry>"
	reasonParentMenu  = "needs a menu item without a parent on the same surface"
	reasonHoverParent = "a hover item has no parent"
)

func validateActions(parsed Manifest) error {
	key := member(keyContrib, "actions")
	for index, action := range parsed.Contributes.Actions {
		if err := validateAction(parsed, element(key, index), action); err != nil {
			return err
		}
	}
	return nil
}

func validateAction(
	parsed Manifest,
	key string,
	action Action,
) error {
	if !isToken(action.ID) {
		return reject(member(key, "id"), reasonToken)
	}
	if err := validateActionEnums(key, action); err != nil {
		return err
	}
	if err := requireFields(required{key: member(key, "label"), value: action.Label}); err != nil {
		return err
	}
	if err := validateActionParts(key, action); err != nil {
		return err
	}
	return validateActionTargets(parsed, key, action)
}

func validateActionEnums(
	key string,
	action Action,
) error {
	if err := requireOneOf(member(key, "surface"), action.Surface, surfaceRow, surfaceSpace, surfaceComposer); err != nil {
		return err
	}
	if err := requireOneOf(member(key, "placement"), action.Placement, placementHover, placementMenu); err != nil {
		return err
	}
	return requireOneOf(member(key, "on"), action.On, onAlways, onOwned, onStated)
}

func validateActionParts(
	key string,
	action Action,
) error {
	if err := validateOrder(member(key, "order"), action.Order); err != nil {
		return err
	}
	if action.Input != nil && action.Input.Directory != nil {
		return validateDirectoryInput(member(key, "input"), *action.Input.Directory)
	}
	if action.Confirm != nil {
		return validateConfirm(member(key, "confirm"), *action.Confirm)
	}
	return nil
}

func validateOrder(
	key string,
	order string,
) error {
	if order == "" {
		return nil
	}
	entry, found := strings.CutPrefix(order, orderBefore)
	if !found || entry == "" {
		return reject(key, reasonOrder)
	}
	return nil
}

func validateDirectoryInput(
	key string,
	input DirectoryInput,
) error {
	return requireFields(
		required{key: member(key, "title"), value: input.Title},
		required{key: member(key, "submit"), value: input.Submit},
	)
}

func validateConfirm(
	key string,
	confirm Confirm,
) error {
	return requireFields(
		required{key: member(key, "title"), value: confirm.Title},
		required{key: member(key, "body"), value: confirm.Body},
		required{key: member(key, "confirm-label"), value: confirm.ConfirmLabel},
	)
}

func validateActionTargets(
	parsed Manifest,
	key string,
	action Action,
) error {
	if err := validateParent(parsed, key, action); err != nil {
		return err
	}
	if action.Opens == nil {
		return nil
	}
	return validateOpens(parsed, member(key, "opens"), action.Opens)
}

func validateParent(
	parsed Manifest,
	key string,
	action Action,
) error {
	if action.Parent == "" {
		return nil
	}
	if action.Placement != placementMenu {
		return reject(member(key, "parent"), reasonHoverParent)
	}
	for _, candidate := range parsed.Contributes.Actions {
		if isMenuRoot(candidate, action) {
			return nil
		}
	}
	return reject(member(key, "parent"), reasonParentMenu)
}

func isMenuRoot(
	candidate Action,
	child Action,
) bool {
	named := candidate.ID == child.Parent && candidate.Surface == child.Surface
	return named && candidate.Placement == placementMenu && candidate.Parent == ""
}
