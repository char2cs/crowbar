package diff

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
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
) map[string]route.ActionFunc {
	routes := &actions{reader: r, refs: refs, sides: sides}
	return map[string]route.ActionFunc{
		ActionDiff: routes.diff,
		ActionLog:  routes.log,
	}
}

func reply(
	value any,
	err error,
) (
	result answer.ActionResult,
	failure error,
) {
	if err != nil {
		return answer.ActionResult{}, GuestError(err)
	}
	encoded, err := codec.EncodeJSON(value)
	if err != nil {
		return answer.ActionResult{}, problem.Failed(err.Error())
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}
