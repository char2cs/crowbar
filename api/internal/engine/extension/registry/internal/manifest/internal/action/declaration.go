package action

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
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
	reasonOrder       = "must be before:<entry>"
	reasonParentMenu  = "needs a menu item without a parent on the same surface"
	reasonHoverParent = "a hover item has no parent"
	reasonNoPlacement = "the button on the New thread row has no placement"
	reasonOneButton   = "at most one action may be on the surface new-thread"
	reasonNoCommand   = "only a command opens a command of Crowbar"
)

type Declaration struct {
	ID        string        `yaml:"id"`
	Surface   string        `yaml:"surface"`
	Placement string        `yaml:"placement"`
	Label     string        `yaml:"label"`
	Icon      string        `yaml:"icon"`
	Tooltip   string        `yaml:"tooltip"`
	Order     string        `yaml:"order"`
	Parent    string        `yaml:"parent"`
	On        string        `yaml:"on"`
	Input     *Input        `yaml:"input"`
	Hold      bool          `yaml:"hold"`
	Retry     bool          `yaml:"retry"`
	Opens     *open.Targets `yaml:"opens"`
	Confirm   *Confirm      `yaml:"confirm"`
}

func CheckActions(
	listing check.Listing,
	actions []Declaration,
	pages open.Pages,
) error {
	key := refuse.Member(refuse.KeyContrib, "actions")
	for index, action := range actions {
		at := refuse.Element(key, index)
		if err := validateAction(actions, pages, at, action); err != nil {
			return err
		}
		if err := check.RequireIcon(listing, refuse.Member(at, "icon"), action.Icon); err != nil {
			return err
		}
	}
	return validateOneButton(key, actions)
}

func validateOneButton(
	key string,
	actions []Declaration,
) error {
	surfaces := make([]string, 0, len(actions))
	for _, action := range actions {
		surfaces = append(surfaces, action.Surface)
	}
	first := slices.Index(surfaces, surfaceNewThread)
	if first >= 0 && slices.Contains(surfaces[first+1:], surfaceNewThread) {
		return refuse.Reject(key, reasonOneButton)
	}
	return nil
}

func validateAction(
	actions []Declaration,
	pages open.Pages,
	key string,
	action Declaration,
) error {
	if !check.IsToken(action.ID) {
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
	return validateActionTargets(actions, pages, key, action)
}

func validateActionEnums(
	key string,
	action Declaration,
) error {
	err := refuse.OneOf(refuse.Member(key, "surface"), action.Surface, surfaceRow, surfaceSpace, surfaceComposer, surfaceNewThread)
	if err != nil {
		return err
	}
	if err = validatePlacement(key, action); err != nil {
		return err
	}
	return refuse.OneOf(refuse.Member(key, "on"), action.On, onAlways, onOwned, onStated)
}

func validatePlacement(
	key string,
	action Declaration,
) error {
	at := refuse.Member(key, "placement")
	if action.Surface != surfaceNewThread {
		return refuse.OneOf(at, action.Placement, placementHover, placementMenu)
	}
	if action.Placement != "" {
		return refuse.Reject(at, reasonNoPlacement)
	}
	return refuse.Fields(refuse.Required{Key: refuse.Member(key, "icon"), Value: action.Icon})
}

func validateActionParts(
	key string,
	action Declaration,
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
	input DirectoryInput,
) error {
	return refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "title"), Value: input.Title},
		refuse.Required{Key: refuse.Member(key, "submit"), Value: input.Submit},
	)
}

func validateConfirm(
	key string,
	confirm Confirm,
) error {
	return refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "title"), Value: confirm.Title},
		refuse.Required{Key: refuse.Member(key, "body"), Value: confirm.Body},
		refuse.Required{Key: refuse.Member(key, "confirm-label"), Value: confirm.ConfirmLabel},
	)
}

func validateActionTargets(
	actions []Declaration,
	pages open.Pages,
	key string,
	action Declaration,
) error {
	if err := validateParent(actions, key, action); err != nil {
		return err
	}
	if action.Opens == nil {
		return nil
	}
	if action.Opens.Command != "" {
		return refuse.Reject(refuse.Member(refuse.Member(key, "opens"), "command"), reasonNoCommand)
	}
	return open.Check(pages, refuse.Member(key, "opens"), action.Opens)
}

func validateParent(
	actions []Declaration,
	key string,
	action Declaration,
) error {
	if action.Parent == "" {
		return nil
	}
	if action.Placement != placementMenu {
		return refuse.Reject(refuse.Member(key, "parent"), reasonHoverParent)
	}
	for _, candidate := range actions {
		if isMenuRoot(candidate, action) {
			return nil
		}
	}
	return refuse.Reject(refuse.Member(key, "parent"), reasonParentMenu)
}

func isMenuRoot(
	candidate Declaration,
	child Declaration,
) bool {
	named := candidate.ID == child.Parent && candidate.Surface == child.Surface
	return named && candidate.Placement == placementMenu && candidate.Parent == ""
}
