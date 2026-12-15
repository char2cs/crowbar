package export_test

import (
	"errors"
	"strconv"
	"testing"

	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/export"
)

func failWith(err error) guest.ActionFunc {
	return func(
		guest.Call,
		string,
	) (
		guest.ActionResult,
		error,
	) {
		return guest.ActionResult{}, err
	}
}

func describeError(failure *types.Error) string {
	if denied := failure.Denied(); denied != nil {
		return describeDenial(denied)
	}
	if conflict := failure.Conflict(); conflict != nil {
		return "conflict:" + strconv.FormatUint(*conflict, 10)
	}
	for kind, text := range map[string]*string{
		"unavailable": failure.Unavailable(),
		"invalid":     failure.Invalid(),
		"not-found":   failure.NotFound(),
		"failed":      failure.Failed(),
	} {
		if text != nil {
			return kind + ":" + *text
		}
	}
	return failure.String()
}

func describeDenial(denial *types.Denial) string {
	if refused := denial.Refused(); refused != nil {
		return "refused:" + *refused
	}
	return "needs-approval:" + *denial.NeedsApproval()
}

func TestErrorsMapToTheContract(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"invalid", guest.Invalid("bad"), "invalid:bad"},
		{"failed", guest.Failed("exit 1"), "failed:exit 1"},
		{"refused", guest.Refused("loop cap"), "refused:loop cap"},
		{"needs approval", guest.NeedsApproval("process:git"), "needs-approval:process:git"},
		{"work at risk", guest.WorkAtRisk("1 commit"), "refused:work-at-risk 1 commit"},
		{"unavailable", guest.Error{Kind: guest.KindUnavailable, Message: "busy"}, "unavailable:busy"},
		{"not found", guest.Error{Kind: guest.KindNotFound, Message: "gone"}, "not-found:gone"},
		{"conflict", guest.Error{Kind: guest.KindConflict, Revision: 7}, "conflict:7"},
		{"timeout", guest.Error{Kind: guest.KindTimeout}, "timeout"},
		{"cancelled", guest.Error{Kind: guest.KindCancelled}, "cancelled"},
		{"full", guest.Error{Kind: guest.KindFull}, "full"},
		{"plain", errors.New("boom"), "failed:boom"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bound(guest.Routes{Actions: map[string]guest.ActionFunc{"git.x": failWith(tc.err)}})
			result := witguest.Exports.Action("git.x", types.Context{}, "{}")
			requireEqual(t, describeError(result.Err()), tc.want)
		})
	}
}

func TestUnknownActionIsInvalid(t *testing.T) {
	bound(guest.Routes{})
	result := witguest.Exports.Action("git.nothing", types.Context{}, "{}")
	requireEqual(t, describeError(result.Err()), "invalid:unknown action: git.nothing")
}

func TestDecodeErrorInvertsEncode(t *testing.T) {
	cases := []struct {
		name string
		err  guest.Error
	}{
		{"refused", guest.Refused("loop")},
		{"needs approval", guest.NeedsApproval("process:git")},
		{"unavailable", guest.Error{Kind: guest.KindUnavailable, Message: "down"}},
		{"invalid", guest.Invalid("bad")},
		{"not found", guest.Error{Kind: guest.KindNotFound, Message: "gone"}},
		{"conflict", guest.Error{Kind: guest.KindConflict, Message: "revision 7", Revision: 7}},
		{"timeout", guest.Error{Kind: guest.KindTimeout, Message: "timeout"}},
		{"cancelled", guest.Error{Kind: guest.KindCancelled, Message: "cancelled"}},
		{"full", guest.Error{Kind: guest.KindFull, Message: "full"}},
		{"failed", guest.Failed("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bound(guest.Routes{Actions: map[string]guest.ActionFunc{"git.x": failWith(tc.err)}})
			result := witguest.Exports.Action("git.x", types.Context{}, "{}")
			requireEqual(t, export.DecodeError(*result.Err()), tc.err)
		})
	}
}
