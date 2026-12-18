package action

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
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

func CheckActions(parsed document.Manifest) error {
	key := refuse.Member(refuse.KeyContrib, "actions")
	for index, action := range parsed.Contributes.Actions {
		if err := validateAction(parsed, refuse.Element(key, index), action); err != nil {
			return err
		}
	}
	return nil
}

func validateAction(
	parsed document.Manifest,
	key string,
	action document.Action,
) error {
	if !charset.IsToken(action.ID) {
		return refuse.Reject(refuse.Member(key, "id"), refuse.ReasonToken)
	}
	if err := validateActionEnums(key, action); err != nil {
		return err
	}
	if err := refuse.Fields(refuse.Required{Key: refuse.Member(key, "label"), Value: action.Label}); err != nil {
		return err
	}
	if err := validateActionParts(key, action); err != nil {
		return err
	}
	return validateActionTargets(parsed, key, action)
}

func validateActionEnums(
	key string,
	action document.Action,
) error {
	if err := refuse.OneOf(refuse.Member(key, "surface"), action.Surface, surfaceRow, surfaceSpace, surfaceComposer); err != nil {
		return err
	}
	if err := refuse.OneOf(refuse.Member(key, "placement"), action.Placement, placementHover, placementMenu); err != nil {
		return err
	}
	return refuse.OneOf(refuse.Member(key, "on"), action.On, onAlways, onOwned, onStated)
}

func validateActionParts(
	key string,
	action document.Action,
) error {
	if err := validateOrder(refuse.Member(key, "order"), action.Order); err != nil {
		return err
	}
	if action.Input != nil && action.Input.Directory != nil {
		return validateDirectoryInput(refuse.Member(key, "input"), *action.Input.Directory)
	}
	if action.Confirm != nil {
		return validateConfirm(refuse.Member(key, "confirm"), *action.Confirm)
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
		return refuse.Reject(key, reasonOrder)
	}
	return nil
}

func validateDirectoryInput(
	key string,
	input document.DirectoryInput,
) error {
	return refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "title"), Value: input.Title},
		refuse.Required{Key: refuse.Member(key, "submit"), Value: input.Submit},
	)
}

func validateConfirm(
	key string,
	confirm document.Confirm,
) error {
	return refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "title"), Value: confirm.Title},
		refuse.Required{Key: refuse.Member(key, "body"), Value: confirm.Body},
		refuse.Required{Key: refuse.Member(key, "confirm-label"), Value: confirm.ConfirmLabel},
	)
}

func validateActionTargets(
	parsed document.Manifest,
	key string,
	action document.Action,
) error {
	if err := validateParent(parsed, key, action); err != nil {
		return err
	}
	if action.Opens == nil {
		return nil
	}
	return validateOpens(parsed, refuse.Member(key, "opens"), action.Opens)
}

func validateParent(
	parsed document.Manifest,
	key string,
	action document.Action,
) error {
	if action.Parent == "" {
		return nil
	}
	if action.Placement != placementMenu {
		return refuse.Reject(refuse.Member(key, "parent"), reasonHoverParent)
	}
	for _, candidate := range parsed.Contributes.Actions {
		if isMenuRoot(candidate, action) {
			return nil
		}
	}
	return refuse.Reject(refuse.Member(key, "parent"), reasonParentMenu)
}

func isMenuRoot(
	candidate document.Action,
	child document.Action,
) bool {
	named := candidate.ID == child.Parent && candidate.Surface == child.Surface
	return named && candidate.Placement == placementMenu && candidate.Parent == ""
}
