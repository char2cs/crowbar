package contribution

import (
	"slices"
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
	reasonOrderForm   = "must be before:<core entry>"
	reasonOrderSpace  = "only a Space menu item has an order"
	reasonParentMenu  = "needs a menu item without a parent on the same surface"
	reasonHoverParent = "a hover item has no parent"
)

func isCoreSpaceEntry(entry string) bool {
	switch entry {
	case "rename", "change-icon", "new-folder", "delete-space":
		return true
	}
	return false
}

func checkActions(set Set) error {
	key := member(keyContrib, "actions")
	for index, action := range set.Actions {
		if err := checkAction(set, element(key, index), action); err != nil {
			return err
		}
	}
	return rejectDuplicate(key, declaredIDs(set))
}

func checkAction(
	set Set,
	key string,
	action Action,
) error {
	if err := requireToken(member(key, "id"), action.ID); err != nil {
		return err
	}
	if err := checkActionEnums(key, action); err != nil {
		return err
	}
	if err := requireFields(field{key: member(key, "label"), value: action.Label}); err != nil {
		return err
	}
	if err := checkActionParts(key, action); err != nil {
		return err
	}
	if err := checkParent(set, key, action); err != nil {
		return err
	}
	return checkActionOpens(set, key, action)
}

func checkActionEnums(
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

func checkActionParts(
	key string,
	action Action,
) error {
	if err := checkOrder(member(key, "order"), action); err != nil {
		return err
	}
	if action.Input != nil {
		err := requireFields(
			field{key: member(member(key, "input"), "title"), value: action.Input.Title},
			field{key: member(member(key, "input"), "submit"), value: action.Input.Submit},
		)
		if err != nil {
			return err
		}
	}
	if action.Confirm == nil {
		return nil
	}
	at := member(key, "confirm")
	return requireFields(
		field{key: member(at, "title"), value: action.Confirm.Title},
		field{key: member(at, "body"), value: action.Confirm.Body},
		field{key: member(at, "confirm-label"), value: action.Confirm.ConfirmLabel},
	)
}

func checkOrder(
	key string,
	action Action,
) error {
	if action.Order == "" {
		return nil
	}
	if action.Surface != surfaceSpace {
		return reject(key, reasonOrderSpace)
	}
	entry, found := strings.CutPrefix(action.Order, orderBefore)
	if !found || !isCoreSpaceEntry(entry) {
		return reject(key, reasonOrderForm)
	}
	return nil
}

func checkParent(
	set Set,
	key string,
	action Action,
) error {
	if action.Parent == "" {
		return nil
	}
	if action.Placement != placementMenu {
		return reject(member(key, "parent"), reasonHoverParent)
	}
	if slices.ContainsFunc(set.Actions, func(candidate Action) bool { return isMenuRoot(candidate, action) }) {
		return nil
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
