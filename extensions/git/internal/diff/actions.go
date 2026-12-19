package diff

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	ActionDiff = "git.diff"
	ActionLog  = "git.log"
)

type actions struct {
	reader *Reader
	refs   arg.Refs
	sides  port.Sides
}

func (r *Reader) Actions(
	refs arg.Refs,
	sides port.Sides,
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
		return answer.ActionResult{}, arg.GuestError(err)
	}
	encoded, err := codec.EncodeJSON(value)
	if err != nil {
		return answer.ActionResult{}, problem.Failed(err.Error())
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}

func (a *actions) diff(
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	var req arg.Request
	if err = guest.DecodeValues(call, values, &req); err != nil {
		return answer.ActionResult{}, err
	}
	ref, err := arg.Resolve(a.refs, call, req.Commit)
	if err != nil {
		return answer.ActionResult{}, arg.GuestError(err)
	}
	view := scoped{reader: a.reader, Dir: call.CWD, Ref: ref, ranged: req.Commit != ""}
	switch req.View {
	case arg.ViewFiles:
		return reply(view.files())
	case arg.ViewOutline:
		return reply(view.outline())
	case arg.ViewPatch:
		return reply(a.reader.Patch(call.CWD, ref, req.Path, req.MaxLines))
	case arg.ViewSides:
		return reply(a.sides.Read(call.CWD, ref, req.Path, req.OldPath))
	}
	return answer.ActionResult{}, problem.Invalid(fmt.Sprintf(arg.UnknownViewFmt, req.View))
}

func (a *actions) log(
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	var req arg.Request
	if err = guest.DecodeValues(call, values, &req); err != nil {
		return answer.ActionResult{}, err
	}
	return reply(a.reader.Log(call.CWD, req.Limit, req.Skip))
}

type scoped struct {
	reader *Reader
	Dir    string
	Ref    string
	ranged bool
}

func (s scoped) files() (
	files []summary.Summary,
	err error,
) {
	if s.ranged {
		return s.reader.RangeFiles(s.Dir, s.Ref)
	}
	return s.reader.Files(s.Dir, s.Ref)
}

func (s scoped) outline() (
	files []scan.FileOutline,
	err error,
) {
	if s.ranged {
		return s.reader.RangeOutline(s.Dir, s.Ref)
	}
	return s.reader.Outline(s.Dir, s.Ref)
}
