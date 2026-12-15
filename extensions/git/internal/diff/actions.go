package diff

import (
	"encoding/json"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	ActionDiff = "git.diff"
	ActionLog  = "git.log"
)

type actions struct {
	reader *Reader
	refs   Refs
	sides  Sides
}

func (r *Reader) Actions(
	refs Refs,
	sides Sides,
) map[string]guest.ActionFunc {
	routes := &actions{reader: r, refs: refs, sides: sides}
	return map[string]guest.ActionFunc{
		ActionDiff: routes.diff,
		ActionLog:  routes.log,
	}
}

func reply(
	value any,
	err error,
) (
	result guest.ActionResult,
	failure error,
) {
	if err != nil {
		return guest.ActionResult{}, guestError(err)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return guest.ActionResult{}, guest.Failed(err.Error())
	}
	return guest.ActionResult{Value: string(encoded)}, nil
}
