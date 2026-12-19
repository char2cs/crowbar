package diff

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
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
		return guest.ActionResult{}, arg.GuestError(err)
	}
	encoded, err := guest.EncodeJSON(value)
	if err != nil {
		return guest.ActionResult{}, guest.Failed(err.Error())
	}
	return guest.ActionResult{Value: string(encoded)}, nil
}

func (a *actions) diff(
	call guest.Call,
	values string,
) (
	result guest.ActionResult,
	err error,
) {
	var req arg.Request
	if err = guest.DecodeValues(call, values, &req); err != nil {
		return guest.ActionResult{}, err
	}
	ref, err := arg.Resolve(a.refs, call, req.Commit)
	if err != nil {
		return guest.ActionResult{}, arg.GuestError(err)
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
	return guest.ActionResult{}, guest.Invalid(fmt.Sprintf(arg.UnknownViewFmt, req.View))
}

func (a *actions) log(
	call guest.Call,
	values string,
) (
	result guest.ActionResult,
	err error,
) {
	var req arg.Request
	if err = guest.DecodeValues(call, values, &req); err != nil {
		return guest.ActionResult{}, err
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
