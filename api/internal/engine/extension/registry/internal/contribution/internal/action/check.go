package action

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
)

const (
	surfaceRow        = "row"
	surfaceSpace      = "space"
	surfaceComposer   = "composer"
	surfaceNewThread  = "new-thread"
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
	reasonModalRow    = "a modal opens only from a row button or menu item"
	reasonNoPlacement = "the button on the New thread row has no placement"
	reasonNoCommand   = "only a command opens a command of Crowbar"
)

func isCoreSpaceEntry(entry string) bool {
	switch entry {
	case "rename", "change-icon", "new-folder", "delete-space":
		return true
	}
	return false
}

func Check(
	actions []Declaration,
	declared []string,
	targets open.Targets,
) error {
	key := check.Member(check.KeyContrib, "actions")
	for index, action := range actions {
		if err := checkAction(actions, targets, check.Element(key, index), action); err != nil {
			return err
		}
	}
	return check.Duplicate(key, declared)
}

func CheckClose(
	actions []Declaration,
	declared []string,
) error {
	key := check.Member(check.KeyContrib, "actions")
	for index, action := range actions {
		if action.Opens == nil {
			continue
		}
		at := check.Member(check.Member(check.Element(key, index), "opens"), "on-close")
		if err := check.Declared(at, action.Opens.OnClose, declared); err != nil {
			return err
		}
	}
	return nil
}

func checkAction(
	actions []Declaration,
	targets open.Targets,
	key string,
	action Declaration,
) error {
	if err := check.Token(check.Member(key, "id"), action.ID); err != nil {
		return err
	}
	if err := checkActionEnums(key, action); err != nil {
		return err
	}
	if err := check.Fields(check.Field{Key: check.Member(key, "label"), Value: action.Label}); err != nil {
		return err
	}
	if err := checkActionParts(key, action); err != nil {
		return err
	}
	if err := checkParent(actions, key, action); err != nil {
		return err
	}
	return checkOpens(targets, key, action)
}

func checkActionEnums(
	key string,
	action Declaration,
) error {
	at := check.Member(key, "surface")
	if err := check.OneOf(at, action.Surface, surfaceRow, surfaceSpace, surfaceComposer, surfaceNewThread); err != nil {
		return err
	}
	if err := checkPlacement(key, action); err != nil {
		return err
	}
	return check.OneOf(check.Member(key, "on"), action.On, onAlways, onOwned, onStated)
}

func checkPlacement(
	key string,
	action Declaration,
) error {
	at := check.Member(key, "placement")
	if action.Surface != surfaceNewThread {
		return check.OneOf(at, action.Placement, placementHover, placementMenu)
	}
	if action.Placement != "" {
		return check.Reject(at, reasonNoPlacement)
	}
	return check.Fields(check.Field{Key: check.Member(key, "icon"), Value: action.Icon})
}

func checkActionParts(
	key string,
	action Declaration,
) error {
	if err := checkOrder(check.Member(key, "order"), action); err != nil {
		return err
	}
	if action.Input != nil {
		err := check.Fields(
			check.Field{Key: check.Member(check.Member(key, "input"), "title"), Value: action.Input.Title},
			check.Field{Key: check.Member(check.Member(key, "input"), "submit"), Value: action.Input.Submit},
		)
		if err != nil {
			return err
		}
	}
	if action.Confirm == nil {
		return nil
	}
	at := check.Member(key, "confirm")
	return check.Fields(
		check.Field{Key: check.Member(at, "title"), Value: action.Confirm.Title},
		check.Field{Key: check.Member(at, "body"), Value: action.Confirm.Body},
		check.Field{Key: check.Member(at, "confirm-label"), Value: action.Confirm.ConfirmLabel},
	)
}

func checkOrder(
	key string,
	action Declaration,
) error {
	if action.Order == "" {
		return nil
	}
	if action.Surface != surfaceSpace {
		return check.Reject(key, reasonOrderSpace)
	}
	entry, found := strings.CutPrefix(action.Order, orderBefore)
	if !found || !isCoreSpaceEntry(entry) {
		return check.Reject(key, reasonOrderForm)
	}
	return nil
}

func checkParent(
	actions []Declaration,
	key string,
	action Declaration,
) error {
	if action.Parent == "" {
		return nil
	}
	if action.Placement != placementMenu {
		return check.Reject(check.Member(key, "parent"), reasonHoverParent)
	}
	if slices.ContainsFunc(actions, func(candidate Declaration) bool { return isMenuRoot(candidate, action) }) {
		return nil
	}
	return check.Reject(check.Member(key, "parent"), reasonParentMenu)
}

func isMenuRoot(
	candidate Declaration,
	child Declaration,
) bool {
	named := candidate.ID == child.Parent && candidate.Surface == child.Surface
	return named && candidate.Placement == placementMenu && candidate.Parent == ""
}

func checkOpens(
	targets open.Targets,
	key string,
	action Declaration,
) error {
	if action.Opens == nil {
		return nil
	}
	at := check.Member(key, "opens")
	if action.Opens.Command != "" {
		return check.Reject(check.Member(at, "command"), reasonNoCommand)
	}
	if action.Opens.Modal != "" && action.Surface != surfaceRow {
		return check.Reject(check.Member(at, "modal"), reasonModalRow)
	}
	return open.Check(targets, at, action.Opens)
}
