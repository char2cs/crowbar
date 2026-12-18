package diff

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func (a *actions) diff(
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	var req request
	if err = guest.DecodeValues(call, values, &req); err != nil {
		return answer.ActionResult{}, err
	}
	ref, err := Resolve(a.refs, call, req.Commit)
	if err != nil {
		return answer.ActionResult{}, GuestError(err)
	}
	view := scoped{reader: a.reader, dir: call.CWD, ref: ref, ranged: req.Commit != ""}
	switch req.View {
	case viewFiles:
		return reply(view.files())
	case viewOutline:
		return reply(view.outline())
	case viewPatch:
		return reply(a.reader.Patch(call.CWD, ref, req.Path, req.MaxLines))
	case viewSides:
		return reply(a.sides.Read(call.CWD, ref, req.Path, req.OldPath))
	}
	return answer.ActionResult{}, problem.Invalid(fmt.Sprintf(unknownViewFmt, req.View))
}
